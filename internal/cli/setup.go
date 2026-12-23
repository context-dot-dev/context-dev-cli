package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"
)

type setupFlags struct {
	clients                                                                                       []string
	scope                                                                                         string
	all, yes, browser, offline, strict, confirmStrict, skipInstall, migrate, withMCP, installOnly bool
}

const (
	probeQuery = "Context.dev web search"
	probePage  = "https://docs.context.dev/introduction"

	legacyNotice = "Legacy installation detected. Review scripts before using init --migrate. For a single public query use search --online."
)

func (a *application) setup(init bool) *cobra.Command {
	var flags setupFlags
	name, summary := "setup", "Manage agent skills, routing preferences and MCP"
	if init {
		name, summary = "init", "Install the CLI for this user and set up detected agents"
	}
	run := func(c *cobra.Command, _ []string) error { return a.configure(c.Context(), c.Name(), flags) }
	c := command(name, summary, 0, 0, run)
	c.Annotations = map[string]string{"preview": "yes"}
	f := c.PersistentFlags()
	f.StringSliceVar(&flags.clients, "client", nil, "Clients: codex, claude-code, cursor, opencode, agy (user only), gemini, copilot, windsurf, openclaw, hermes, pi, goose, cline")
	f.BoolVar(&flags.all, "all", false, "Select all detected clients")
	f.BoolVarP(&flags.yes, "yes", "y", false, "Apply the displayed setup without prompting (except strict mode)")
	f.StringVar(&flags.scope, "scope", "user", "user or project")
	c.Example = "  context-dev " + name + " --dry-run\n  context-dev " + name + " --client codex,claude-code"
	if init {
		f.BoolVar(&flags.browser, "browser", false, "Also sign in through the browser")
		f.BoolVar(&flags.offline, "offline", false, "Finish without offering a sample search or sign-in")
		f.BoolVar(&flags.installOnly, "install-only", false, "Install just the executable without editing agent settings")
		f.BoolVar(&flags.skipInstall, "skip-install", false, "Only configure the current installation")
		f.BoolVar(&flags.migrate, "migrate", false, "Confirm that root search now sends queries online after auditing old scripts")
		f.BoolVar(&flags.withMCP, "mcp", false, "Also register the local MCP server where supported")
		return c
	}
	for _, sub := range []struct{ name, description string }{
		{"skills", "Install just the Context web skill"},
		{"build", "Install the skill for adding Context.dev to an app's code"},
		{"refresh", "Update only existing managed skills and instructions in this scope"},
		{"defaults", "Prefer Context for public web research, keeping native fallback unless --strict"},
		{"mcp", "Register local MCP research tools with supported clients"},
		{"undo", "Remove only the selected setup changes made by this CLI"},
	} {
		child := command(sub.name, sub.description, 0, 0, run)
		child.Annotations = map[string]string{"preview": "yes"}
		if sub.name == "defaults" {
			child.Flags().BoolVar(&flags.strict, "strict", false, "Restrict built-in web tools in one supported user client after verification")
			child.Flags().BoolVar(&flags.confirmStrict, "confirm-strict", false, "Explicitly approve that client’s native tool restrictions")
		}
		c.AddCommand(child)
	}
	c.AddCommand(command("status", "Inspect managed integrations without making changes", 0, 0, func(c *cobra.Command, _ []string) error {
		_, scope, e := setupScope(flags)
		if e != nil {
			return e
		}
		if !c.Flags().Changed("scope") {
			scope = "" // By default show all managed projects as well as personal integrations.
		}
		state, e := integrationStatusFor(scope, flags.clients)
		if e != nil {
			return e
		}
		return a.report(state, stateSummary(state))
	}))
	return c
}
func stateSummary(state []object) string {
	var lines []string
	for _, item := range state {
		lines = append(lines, fmt.Sprintf("%s  %s  %s  %s", item["client"], item["kind"], item["state"], item["path"]))
	}
	if len(lines) == 0 {
		return "No managed integrations. Run context-dev setup."
	}
	return strings.Join(lines, "\n")
}

func setupScope(flags setupFlags) (string, string, error) {
	user, err := os.UserHomeDir()
	if err != nil {
		return "", "", err
	}
	if flags.all && len(flags.clients) > 0 {
		return "", "", invalid("Choose --client or --all")
	}
	known := clients(user, false)
	for _, key := range flags.clients {
		if !slices.ContainsFunc(known, func(c client) bool { return c.name == key }) {
			return "", "", invalid("Unknown client %q. See context-dev setup --help", key)
		}
	}
	if flags.scope == "user" {
		return user, "user", nil
	}
	if flags.scope != "project" {
		return "", "", invalid("--scope must be user or project")
	}
	if slices.Contains(flags.clients, "agy") {
		return "", "", invalid("Antigravity CLI supports personal setup only. Run context-dev setup --client agy")
	}
	base, err := os.Getwd()
	if err != nil {
		return "", "", err
	}
	scope, err := filepath.EvalSymlinks(base)
	return user, scope, err
}

func detectedClients(home string) []string {
	var names []string
	var agy client
	var geminiDirOnly string
	for _, c := range clients(home, false) {
		if c.name == "agy" {
			agy = c
		}
		_, err := exec.LookPath(c.binary)
		// A popular database migration tool is also named goose.
		if (err != nil || c.name == "goose") && !exists(c.dir) {
			continue
		}
		if c.name == "gemini" && err != nil && !exists(c.mcp) {
			geminiDirOnly = c.dir
		}
		names = append(names, c.name)
	}
	// Antigravity also creates ~/.gemini. Its skill file is evidence of
	// an installation, but the empty directories left after undo are not.
	if geminiDirOnly == filepath.Dir(agy.dir) {
		if slices.Contains(names, "agy") || (checkParents(home, agy.skill, "Antigravity") == nil && exists(agy.skill)) ||
			(checkParents(home, buildSkill(agy.skill), "Antigravity") == nil && exists(buildSkill(agy.skill))) {
			names = slices.DeleteFunc(names, func(name string) bool { return name == "gemini" })
		}
	}
	return names
}

func targets(kind string, flags setupFlags, m manifest) ([]entry, []string, error) {
	if flags.installOnly {
		if flags.skipInstall || flags.all || len(flags.clients) > 0 || flags.withMCP || flags.scope != "user" {
			return nil, nil, invalid("--install-only cannot be combined with agent or scope options")
		}
		return nil, nil, nil
	}
	user, scope, err := setupScope(flags)
	if err != nil {
		return nil, nil, err
	}
	base := user
	if scope != "user" {
		base = scope
	}
	if flags.strict && (len(flags.clients) != 1 || scope != "user") {
		return nil, nil, invalid("--strict requires one explicit user client, codex or claude-code")
	}
	if flags.confirmStrict && !flags.strict {
		return nil, nil, invalid("--confirm-strict requires --strict")
	}
	if scope != "user" && (kind == "mcp" || flags.withMCP) {
		return nil, nil, invalid("MCP registrations are user-scoped")
	}
	if kind == "refresh" {
		var selected []entry
		for _, item := range m {
			if item.Scope != scope || (item.Kind != "skill" && item.Kind != "rule") {
				continue
			}
			if len(flags.clients) > 0 && !slices.ContainsFunc(item.owners(), func(owner string) bool { return slices.Contains(flags.clients, owner) }) {
				continue
			}
			// Removing a skill is a user decision. Refresh never recreates it.
			_, _, present, err := item.inspect()
			if err != nil {
				return nil, nil, err
			}
			if present {
				selected = append(selected, item)
			}
		}
		slices.SortFunc(selected, func(a, b entry) int { return strings.Compare(a.key(), b.key()) })
		return selected, nil, nil
	}
	if kind == "undo" || kind == "uninstall" {
		var result []entry
		for _, item := range m {
			if item.Scope != scope {
				continue
			}
			// Disconnecting agents keeps the command itself reachable.
			if item.Kind == "path" && kind == "undo" {
				continue
			}
			if len(flags.clients) != 0 {
				// Several clients can read the same AGENTS.md or skill. Keep the
				// one managed copy until the last configured client is removed.
				remaining := slices.DeleteFunc(item.owners(), func(name string) bool {
					return slices.Contains(flags.clients, name)
				})
				if len(remaining) > 0 {
					item.Client, item.Shared = remaining[0], remaining[1:]
					m[item.key()] = item
					continue
				}
			}
			result = append(result, item)
		}
		slices.SortFunc(result, func(a, b entry) int { return strings.Compare(a.key(), b.key()) })
		return result, nil, nil
	}
	var result []entry
	var notices []string
	selected := flags.clients
	if len(selected) == 0 {
		selected = detectedClients(user)
	}
	for _, cl := range clients(base, scope != "user") {
		if !slices.Contains(selected, cl.name) {
			continue
		}
		add := func(kind, path string) {
			if path != "" {
				result = append(result, entry{Client: cl.name, Kind: kind, Path: path, Scope: scope})
			}
		}
		if kind == "build" {
			add("skill", buildSkill(cl.skill))
			continue
		}
		if kind != "mcp" {
			add("skill", cl.skill)
			if kind != "skills" {
				add("rule", cl.rule)
			}
		}
		if kind == "mcp" || flags.withMCP {
			if cl.mcp == "" {
				notices = append(notices, "No supported MCP adapter for "+cl.name)
			} else {
				add("mcp", cl.mcp)
			}
		}
		if flags.strict {
			if cl.strict == "" {
				return nil, nil, invalid("Strict mode supports codex and claude-code")
			}
			add("strict", cl.strict)
		}
	}
	if len(result) == 0 && kind != "init" {
		return nil, nil, invalid("No compatible agents detected. Select one with --client. %s", strings.Join(notices, " "))
	}
	return result, notices, nil
}
func (a *application) confirm(prompt string) bool { return a.ask(prompt+" [y/N] ", false) }

// ask returns enter for a bare Enter. A closed input is always a no.
func (a *application) ask(prompt string, enter bool) bool {
	if !a.interactive {
		return false
	}
	fmt.Fprint(a.stderr, prompt)
	reader := bufio.NewReader(a.in)
	a.in = reader
	line, err := reader.ReadString('\n')
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "y", "yes":
		return true
	case "":
		return enter && err == nil
	}
	return false
}

func setupPlanError(err error, kind string, flags setupFlags, items []entry) error {
	var file *unsafeFileError
	if !errors.As(err, &file) || file.mode&os.ModeSymlink == 0 || (kind != "setup" && kind != "init" && kind != "defaults") {
		return err
	}
	// A shared rule's registered owner may differ from the requested client.
	for _, item := range items {
		if item.Kind != "rule" || item.Path != file.path {
			continue
		}
		f := problem(1, "ERROR", fmt.Sprintf("Refusing to edit %s because it is a symlink. No changes applied.", item.Path))
		retry := "context-dev setup skills --client " + item.Client
		if flags.scope == "project" {
			retry += " --scope project"
		}
		if kind == "init" && !flags.skipInstall {
			f.Message += " Use a terminal and confirm when prompted. If the v2 CLI isn't on PATH, run it with init --install-only or pass just --install-only to the installer script."
		} else {
			f.NextCommand = retry
		}
		f.Message += " To install only the " + item.Client + " skill, run " + retry
		return f
	}
	return err
}

func (a *application) configure(ctx context.Context, kind string, flags setupFlags) error {
	if flags.browser && (a.opts.noInput || a.opts.anonymous || a.opts.json || a.opts.lines) {
		return invalid("--browser needs interactive sign-in")
	}
	if flags.browser && flags.offline {
		return invalid("Choose either --browser or --offline")
	}
	if flags.browser && a.clientID == "" && !a.opts.dryRun {
		return oauthUnavailable()
	}
	if flags.migrate && flags.scope != "user" {
		return invalid("Migration is user scoped")
	}
	var screen *setupScreen
	var shell []entry
	chosen := false // Agents were just picked by hand, so Enter means yes.
	if kind == "init" && !flags.installOnly && !flags.all && len(flags.clients) == 0 && !flags.yes && !a.opts.dryRun && flags.scope == "user" && !flags.withMCP && !flags.skipInstall && !flags.migrate && !flags.browser {
		if a.interactive {
			var proceed bool
			var err error
			if screen, err = a.newSetupScreen(); err != nil {
				return err
			}
			if screen != nil {
				defer screen.close()
				proceed, err = screen.pick(ctx)
				flags.clients = screen.agents()
				flags.installOnly = len(flags.clients) == 0
				shell = screen.shell()
			} else {
				if proceed, err = a.chooseAgents(&flags); proceed {
					shell = a.choosePath()
				}
				chosen = true
			}
			if err != nil {
				return err
			}
			if !proceed {
				if screen != nil {
					screen.close()
				}
				return a.report(object{"applied": false}, "Cancelled.")
			}
		} else if !a.opts.json && !a.opts.lines && !a.opts.noInput {
			// A piped one-line install cannot approve edits to personal agent settings.
			flags.installOnly, flags.yes = true, true
		}
	}
	work, stopWatching := ctx, func() {}
	if screen != nil {
		work, stopWatching = screen.watch(ctx)
		defer stopWatching()
	}
	release := func() {}
	if !a.opts.dryRun {
		var e error
		if release, e = lock(work, "setup"); e != nil {
			if work.Err() != nil {
				return problem(130, "INTERRUPTED", "Operation interrupted. No changes applied.")
			}
			return e
		}
		defer release()
	}
	state, e := readState()
	if e != nil {
		return e
	}
	items, notes, e := targets(kind, flags, state)
	if e != nil {
		return e
	}
	items = append(items, shell...)
	if kind == "mcp" || flags.withMCP {
		mode := ""
		switch {
		case a.opts.anonymous:
			mode = "--anonymous"
		case a.opts.profile != "":
			mode = "--profile=" + a.opts.profile
		}
		if mode != "" {
			for i := range items {
				if items[i].Kind == "mcp" {
					items[i].MCPAuth = mode
				}
			}
			notes = append(notes, "Start local MCP servers with "+mode+". Shell commands keep their own credential settings.")
		}
	}
	changes, e := prepare(state, items, kind == "undo")
	if e != nil {
		return setupPlanError(e, kind, flags, items)
	}
	var plan []string
	var install *binaryPlan
	if kind == "init" && !flags.skipInstall {
		install, e = planInstall(flags.migrate)
		if e != nil {
			return e
		}
		plan = append(plan, install.message)
	}
	action := "Install"
	if kind == "undo" {
		action = "Remove"
	} else if kind == "refresh" {
		action = "Update"
	}
	for _, ch := range changes {
		plan = append(plan, fmt.Sprintf("%s %s %s  %s", action, ch.Client, ch.Kind, ch.Path))
	}
	if flags.migrate {
		plan = append(plan, "Allow root search to send queries online, including from scripts")
	}
	if flags.browser {
		plan = append(plan, "Open Context.dev browser sign-in")
	}
	if flags.strict {
		plan = append(plan, "Restrict native web search (and WebFetch in Claude Code). Restore with context-dev setup undo --client "+flags.clients[0])
		plan = append(plan, "Verify with anonymous search for '"+probeQuery+"' and a Markdown read of "+probePage)
	}
	plan = append(plan, notes...)
	if len(plan) == 0 {
		plan = append(plan, "Already up to date.")
	}
	description := strings.Join(plan, "\n")
	if a.opts.dryRun {
		return a.report(object{"dry_run": true, "plan": plan}, description)
	}
	// The setup screen lists the same files and its Enter key approves them.
	needsConfirmation := screen == nil && (flags.strict && !flags.confirmStrict || !flags.strict && !flags.yes && (len(changes) > 0 || kind == "init"))
	if needsConfirmation {
		if !a.interactive {
			return invalid("Review --dry-run, then pass --yes to apply. Strict mode requires --confirm-strict.")
		}
		fmt.Fprintln(a.stderr, description)
		prompt := "Apply these changes? [y/N] "
		if chosen {
			prompt = "Apply these changes? [Y/n] "
		}
		if !a.ask(prompt, chosen) {
			return a.report(object{"applied": false}, "Cancelled.")
		}
	}
	if flags.strict {
		if !onPath() {
			return invalid("Verify the current context-dev executable is on PATH first")
		}
		if legacySearch() {
			return invalid("Resolve the legacy installation before restricting native tools")
		}
		if e := a.probe(ctx); e != nil {
			return fmt.Errorf("native tools unchanged. Verification failed: %w", e)
		}
	}
	if work.Err() != nil {
		return problem(130, "INTERRUPTED", "Operation interrupted. No changes applied.")
	}
	if install != nil {
		if err := install.apply(); err != nil {
			return err
		}
		if work.Err() != nil && len(changes) > 0 {
			return problem(130, "INTERRUPTED", "Operation interrupted. The CLI is installed and your agent and shell files are unchanged.")
		}
	}
	if len(changes) > 0 || kind == "undo" {
		if e = applyChanges(changes, state); e != nil {
			return e
		}
	}
	if flags.migrate {
		marker, e := statePath("online-search")
		if e != nil {
			return e
		}
		if e = atomicWrite(marker, []byte("v2\n"), 0600); e != nil {
			return e
		}
	}
	if screen != nil {
		// Everything is in place, so Ctrl-C now only skips the offers.
		flags.offline = flags.offline || work.Err() != nil
		stopWatching()
		// The last page can stay open. Don't block other commands meanwhile.
		release()
		return a.finishSetup(ctx, screen, install, flags)
	}
	report := object{"applied": true, "changed": len(changes), "plan": plan, "on_path": onPath()}
	result := fmt.Sprintf("Applied %d integration changes.", len(changes))
	if flags.installOnly {
		result = "Installed the CLI. Run context-dev setup to connect your agents."
	} else if install != nil {
		result = "Context.dev is installed. " + result
	}
	if kind != "undo" && len(items) > len(shell) {
		result += " Start a fresh agent session to discover them."
	}
	if kind == "build" {
		result += "\nIn your app's folder, run context-dev env to save an API key, then ask your agent to add Context.dev."
	}
	if !onPath() && install != nil {
		help := install.pathHelp()
		if home, err := os.UserHomeDir(); err == nil {
			if _, pending := shellEntries(home); pending {
				help = "Open a new terminal to use context-dev there."
			}
		}
		result += "\n" + help
	}
	if legacySearch() {
		result += "\n" + legacyNotice
	}
	if flags.strict {
		report["verified"] = true
		result += "\nAnonymous search and scrape passed."
	}
	if kind == "init" && !flags.installOnly && !flags.offline {
		result += "\nTo test search and page reads, run context-dev doctor --live."
		if !flags.browser && a.clientID != "" {
			result += "\nConnect an account with " + a.loginHint("")
		}
	}
	if !needsConfirmation {
		result = description + "\n\n" + result
	}
	if err := a.report(report, result); err != nil {
		return err
	}
	// Setup is complete. Only an explicit --browser makes sign-in required.
	if flags.browser {
		return a.signIn(ctx, false, requestedAccess{})
	}
	if kind == "init" && a.interactive && !flags.yes && !flags.offline && !flags.installOnly && a.canSignIn() &&
		a.confirm("Sign in now in your browser for more indexes and formats?") {
		return a.optionalSignIn(ctx)
	}
	return nil
}

func (a *application) canSignIn() bool {
	marker, err := statePath("profiles", a.profile())
	return err == nil && !exists(marker) && !a.opts.anonymous && a.clientID != "" && os.Getenv("CONTEXT_DEV_API_KEY") == ""
}

func (a *application) optionalSignIn(ctx context.Context) error {
	if err := a.signIn(ctx, false, requestedAccess{}); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		fmt.Fprintf(a.stderr, "Sign-in didn't finish. Setup is complete. To try again, run %s.\n", a.loginHint(""))
	}
	return nil
}

func (a *application) chooseAgents(flags *setupFlags) (bool, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return false, err
	}
	rows, err := planAgents(home, detectedClients(home))
	if err != nil {
		return false, err
	}
	var detected, ready []string
	for _, r := range rows {
		detected = append(detected, r.client)
		if !r.blocked {
			ready = append(ready, r.client)
		}
	}
	fmt.Fprint(a.stderr, "Context.dev  ·  Search and read the web\n\n")
	if len(detected) == 0 {
		fmt.Fprintln(a.stderr, "No agents detected. You can add them later with context-dev setup.")
		flags.installOnly = true
		return true, nil
	}
	fmt.Fprintln(a.stderr, "Detected  "+strings.Join(detected, ", "))
	explain := func(rows []setupRow) (blocked bool) {
		for _, r := range rows {
			if r.blocked {
				blocked = true
				fmt.Fprintf(a.stderr, "Not ready  %s, %s. For help run context-dev setup --client %s\n", r.client, strings.Join(r.files, " "), r.client)
			}
		}
		return blocked
	}
	explain(rows)
	everyone := "all detected"
	if len(ready) == 0 {
		everyone = "CLI only"
	} else if len(ready) < len(detected) {
		everyone = strings.Join(ready, ", ")
	}
	fmt.Fprintln(a.stderr, "Install the web skill and prefer Context.dev for public research where supported.")
	fmt.Fprintln(a.stderr, "Built-in tools stay available. Undo with context-dev setup undo.")
	reader := bufio.NewReader(a.in)
	a.in = reader
	known := clients(home, false)
	for {
		fmt.Fprint(a.stderr, "Enter for "+everyone+", comma-separated names, - for CLI only, or q to cancel  ")
		line, err := reader.ReadString('\n')
		if err != nil {
			return false, nil
		}
		switch strings.TrimSpace(line) {
		case "q", "Q":
			return false, nil
		case "-":
			flags.installOnly = true
			return true, nil
		case "":
			flags.clients, flags.installOnly = ready, len(ready) == 0
			return true, nil
		}
		var names, unknown []string
		for _, name := range strings.Split(line, ",") {
			name = strings.ToLower(strings.TrimSpace(name))
			// Accept the command people type, such as claude for claude-code.
			i := slices.IndexFunc(known, func(c client) bool { return c.name == name || c.binary == name })
			if i < 0 {
				unknown = append(unknown, name)
				continue
			}
			names = append(names, known[i].name)
		}
		if len(unknown) > 0 {
			fmt.Fprintf(a.stderr, "Unknown agent %s. Names are listed in context-dev setup --help.\n", clean(strings.Join(unknown, ", ")))
			continue
		}
		// Typed names may be agents that weren't detected, so check them too.
		// One that isn't ready would stop setup for all the others.
		picked, err := planAgents(home, names)
		if err != nil {
			return false, err
		}
		if !explain(picked) {
			flags.clients = names
			return true, nil
		}
	}
}

// choosePath makes the same PATH offer as the install screen.
func (a *application) choosePath() []entry {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	items, _ := shellEntries(home)
	var profiles []string
	for _, item := range items {
		profiles = append(profiles, clean(tilde(home, item.Path)))
	}
	if len(items) == 0 || !a.ask("Add context-dev to PATH in "+strings.Join(profiles, " and ")+"? [Y/n] ", true) {
		return nil
	}
	return items
}

// npm prepends its temporary .bin directory. Check what a new shell will find.
func activeCommand() string {
	launcher := os.Getenv("CONTEXT_DEV_LAUNCHER")
	if launcher == "" {
		target, _ := exec.LookPath("context-dev")
		return target
	}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if !filepath.IsAbs(dir) {
			continue
		}
		target, err := exec.LookPath(filepath.Join(dir, "context-dev"))
		if err != nil || sameBinary(launcher, target) {
			continue
		}
		// Windows uses a .cmd shim next to the npm package rather than a symlink.
		if strings.EqualFold(filepath.Ext(target), ".cmd") && sameBinary(launcher, filepath.Join(dir, "..", "@context-dot-dev", "cli", "launcher.cjs")) {
			continue
		}
		return target
	}
	return ""
}
func onPath() bool {
	target := activeCommand()
	here, e := os.Executable()
	if e != nil {
		return false
	}
	return sameBinary(here, target)
}

func (a *application) probe(ctx context.Context) error {
	probe := *a
	probe.check = true
	probe.opts.anonymous = true
	probe.opts.profile = ""
	search, err := probe.request(ctx, "search", object{"query": probeQuery, "index": object{"id": "web"}, "limit": 1})
	if err != nil {
		return err
	}
	if _, ok := search["results"].([]any); !ok {
		return badResponse("search")
	}
	page, err := probe.request(ctx, "scrape", object{"url": probePage, "formats": object{"markdown": true}})
	if err != nil {
		return err
	}
	if obj(page["markdown"])["success"] != true || stringVal(obj(page["markdown"])["data"]) == "" {
		return badResponse("Markdown")
	}
	return nil
}
func (a *application) doctor() *cobra.Command {
	var live bool
	c := command("doctor", "Check installation, PATH, migration and integration health", 0, 0, func(c *cobra.Command, _ []string) error {
		state, e := a.integrationStatus()
		if e != nil {
			return e
		}
		bin, _ := os.Executable()
		active := activeCommand()
		diagnostics := object{"executable": bin, "active": active, "version": a.version, "on_path": onPath(), "legacy_search": legacySearch(), "integrations": state, "oauth_configured": a.clientID != ""}
		lines := []string{"context-dev " + a.version, bin}
		if !onPath() {
			lines = append(lines, "PATH points elsewhere. Active context-dev: "+active)
		}
		if legacySearch() {
			lines = append(lines, "Legacy local search detected. Use --online or audit old scripts and run init --migrate.")
		}
		lines = append(lines, stateSummary(state))
		if live {
			if e = a.probe(c.Context()); e != nil {
				return e
			}
			diagnostics["live"] = "passed"
			lines = append(lines, "Anonymous search and scrape passed.")
		}
		return a.report(diagnostics, strings.Join(lines, "\n"))
	})
	c.Flags().BoolVar(&live, "live", false, "Verify anonymous search and a Markdown read of Context.dev docs")
	return c
}
