// Package cli owns the human and agent interfaces. Only contract.json is generated.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"golang.org/x/term"
)

type object = map[string]any

type application struct {
	in                             io.Reader
	out, stderr, secretOut         io.Writer
	interactive, terminal          bool
	check                          bool
	version, api, issuer, clientID string
	http                           *http.Client
	now                            func() time.Time
	auth                           vault
	openBrowser                    func(string) error
	readSecret                     func(context.Context) (string, error)
	testDisplay                    func() *display
	pollInterval                   time.Duration
	foreground                     func() bool
	opts                           options
}
type options struct {
	agent, json, lines, anonymous, noInput, dryRun bool
	max                                            int
	selectFields, output, profile                  string
	timeout                                        time.Duration
	maxCredits                                     int
	budgetSet, yes, includeBody, follow, wait, all bool
	idempotencyKey, secretFile                     string
	upload                                         *upload
}

func newApp(version, clientID string) *application {
	if clientID == "" {
		clientID = os.Getenv("CONTEXT_DEV_OAUTH_CLIENT_ID")
	}
	return &application{in: os.Stdin, out: os.Stdout, stderr: os.Stderr,
		interactive: term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stderr.Fd())), terminal: term.IsTerminal(int(os.Stdout.Fd())),
		version: version, api: "https://api.context.dev/v1", issuer: "https://www.context.dev", clientID: clientID,
		now: time.Now, auth: systemVault{}, openBrowser: openBrowser, readSecret: readSecret, pollInterval: 10 * time.Second,
		foreground: foregroundTerminal, http: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

type keylessLimit struct {
	ShouldRetry       bool     `json:"should_retry"`
	RetryAfterSeconds int      `json:"retry_after_seconds,omitempty"`
	SharedAcross      []string `json:"shared_across"`
}

type failure struct {
	APIErrorCode       string        `json:"api_error_code,omitempty"`
	ErrorData          *keylessLimit `json:"error_data,omitempty"`
	Status             int           `json:"-"`
	Code               string        `json:"code"`
	Message            string        `json:"message"`
	RequestID          string        `json:"request_id,omitempty"`
	Retry              string        `json:"retry_after,omitempty"`
	Retryable          bool          `json:"retryable"`
	NextCommand        string        `json:"next_command,omitempty"`
	RequiredPermission string        `json:"required_permission,omitempty"`
	ResumeCursor       string        `json:"resume_cursor,omitempty"`
}

func (e *failure) Error() string { return e.Message }
func problem(status int, code, msg string) *failure {
	return &failure{Status: status, Code: code, Message: msg}
}
func invalid(format string, args ...any) error {
	return problem(2, "INVALID_INPUT", fmt.Sprintf(format, args...))
}
func signIn(msg string) error {
	return problem(3, "AUTH_REQUIRED", msg+" Run context-dev login or set CONTEXT_DEV_API_KEY.")
}
func Run(ctx context.Context, args []string, version, clientID string) int {
	return newApp(version, clientID).execute(ctx, args)
}
func (a *application) execute(ctx context.Context, args []string) int {
	root := a.root()
	root.SetIn(a.in)
	root.SetOut(a.out)
	root.SetErr(a.stderr)
	root.SetArgs(args)
	cmd, err := root.ExecuteContextC(ctx)
	// Run only after success so errors remain focused.
	if err == nil {
		a.checkForUpdate(ctx, cmd)
		return 0
	}
	var f *failure
	if !errors.As(err, &f) {
		f = problem(1, "ERROR", err.Error())
		if strings.HasPrefix(err.Error(), "unknown command") || strings.HasPrefix(err.Error(), "unknown flag") {
			f.Status = 2
			f.Code = "INVALID_INPUT"
		}
	}
	if ctx.Err() != nil && f.Code != "INTERRUPTED" {
		f = problem(130, "INTERRUPTED", "Operation interrupted")
	}
	if f.NextCommand == "" {
		switch f.Code {
		case "INVALID_INPUT":
			if cmd != nil {
				f.NextCommand = cmd.CommandPath() + " --help"
			} else {
				f.NextCommand = "context-dev help --all"
			}
		case "AUTH_REQUIRED", "OAUTH_REJECTED", "LOGIN_TIMEOUT", "LOGIN_DENIED":
			if !a.opts.anonymous && (a.opts.profile != "" || os.Getenv("CONTEXT_DEV_API_KEY") == "") {
				f.NextCommand = a.loginHint("")
			} else {
				f.NextCommand = "context-dev status"
			}
		case "CREDITS_EXHAUSTED":
			f.NextCommand = "context-dev usage"
		case "NETWORK_ERROR":
			f.NextCommand = "context-dev doctor"
		case "TIMEOUT":
			f.NextCommand = "context-dev logs --since 1h"
		}
	}
	if a.opts.json || a.opts.agent || a.opts.lines || machineFlag(args) {
		_ = json.NewEncoder(a.stderr).Encode(object{"version": 1, "error": f})
	} else {
		fmt.Fprintf(a.stderr, "%s: %s\n", f.Code, clean(f.Message))
		if f.RequestID != "" {
			fmt.Fprintln(a.stderr, "Request ID", clean(f.RequestID))
		}
		if f.Retry != "" {
			fmt.Fprintln(a.stderr, "Retry after", clean(f.Retry))
		}
		if f.ResumeCursor != "" && !strings.Contains(f.NextCommand, "--cursor "+f.ResumeCursor) {
			fmt.Fprintln(a.stderr, "Resume cursor", f.ResumeCursor)
		}
		if f.NextCommand != "" && !strings.Contains(f.Message, f.NextCommand) {
			fmt.Fprintln(a.stderr, "Next step", f.NextCommand)
		}
	}
	return f.Status
}

func machineFlag(args []string) bool {
	for _, arg := range args {
		switch arg {
		case "--":
			return false
		case "--json", "--jsonl", "--agent":
			return true
		}
	}
	return false
}

func command(use, short string, min, max int, run func(*cobra.Command, []string) error) *cobra.Command {
	return &cobra.Command{Use: use, Short: short, Args: func(c *cobra.Command, args []string) error {
		if len(args) < min || len(args) > max {
			return invalid("Usage: %s. Run %s --help for examples.", c.UseLine(), c.CommandPath())
		}
		return nil
	}, RunE: run}
}

func (a *application) root() *cobra.Command {
	root := &cobra.Command{Use: "context-dev", Short: "Search the web, read pages and track changes.",
		Long:    "Search the web, read pages and track changes.\nBasic web search and Markdown or HTML scraping work without an account.",
		Example: "  context-dev search \"Stripe webhook retries\" --site docs.stripe.com\n  context-dev scrape example.com\n  context-dev map docs.stripe.com --search webhooks\n  context-dev init",
		Version: a.version, SilenceUsage: true, SilenceErrors: true}
	root.SetVersionTemplate("context-dev {{.Version}}\n")
	root.SetFlagErrorFunc(func(_ *cobra.Command, e error) error { return invalid("%s", e) })
	f := root.PersistentFlags()
	o := &a.opts
	f.BoolVar(&o.agent, "agent", false, "Bounded JSON, no prompts or color")
	f.BoolVar(&o.json, "json", false, "Versioned JSON with request and credit metadata")
	f.BoolVar(&o.lines, "jsonl", false, "One JSON record per result")
	f.BoolVar(&o.noInput, "no-input", false, "Never prompt")
	f.BoolVar(&o.anonymous, "anonymous", false, "Ignore credentials and use keyless access")
	f.BoolVar(&o.dryRun, "dry-run", false, "Preview a data request or installation without applying it")
	f.IntVar(&o.max, "max-chars", 0, "Maximum text characters per record (agent default 12000)")
	f.IntVar(&o.maxCredits, "max-credits", 0, "Refuse data requests above this local credit estimate or without a known ceiling")
	f.StringVar(&o.selectFields, "select", "", "Comma-separated fields in each data record")
	f.StringVarP(&o.output, "output", "o", "", "Save data to a new file")
	f.StringVar(&o.profile, "profile", "", "Named OAuth credential, overriding the environment key")
	f.DurationVar(&o.timeout, "timeout", 125*time.Second, "HTTP deadline")
	root.PersistentPreRunE = func(c *cobra.Command, _ []string) error {
		if c.Flags().Changed("idempotency-key") && (len(o.idempotencyKey) < 1 || len(o.idempotencyKey) > 200 || strings.IndexFunc(o.idempotencyKey, func(r rune) bool { return r < 33 || r > 126 }) >= 0) {
			return invalid("--idempotency-key requires 1–200 visible ASCII characters")
		}
		o.budgetSet = c.Flags().Changed("max-credits")
		if o.budgetSet && (o.maxCredits < 0 || c.Annotations["data"] != "yes" && c.Name() != "mcp") {
			return invalid("--max-credits requires a non-negative integer and a data command or mcp")
		}
		if o.follow && o.json {
			return invalid("Use --jsonl instead of --json for --follow")
		}
		if o.agent && (o.follow || o.all) {
			o.lines = true
		}
		if o.agent {
			o.noInput = true
			if !o.lines {
				o.json = true
			}
			if o.max == 0 {
				o.max = 12000
			}
		}
		if o.noInput || o.json || o.lines {
			a.interactive = false
		}
		if o.lines && o.json {
			return invalid("Choose either --json or --jsonl")
		}
		if o.anonymous && o.profile != "" {
			return invalid("Choose --anonymous or --profile")
		}
		if o.timeout <= 0 || o.max < 0 {
			return invalid("--timeout must be positive and --max-chars cannot be negative")
		}
		if o.profile != "" && !profileName.MatchString(o.profile) {
			return invalid("Invalid profile name")
		}
		if o.dryRun && c.Annotations["preview"] != "yes" {
			return invalid("--dry-run is unavailable for %s", c.CommandPath())
		}
		if (o.output != "" || o.selectFields != "") && c.Annotations["data"] != "yes" {
			return invalid("--output and --select require a data command")
		}
		return nil
	}
	root.AddGroup(&cobra.Group{ID: "web", Title: "Web and data"}, &cobra.Group{ID: "automate", Title: "Automation"}, &cobra.Group{ID: "account", Title: "Account and debugging"}, &cobra.Group{ID: "setup", Title: "Sign-in and setup"})
	add := func(group string, cmds ...*cobra.Command) {
		for _, c := range cmds {
			c.GroupID = group
			root.AddCommand(c)
		}
	}
	add("web", a.search(), a.scrape(), a.pack(), a.siteMap(), a.crawl(), a.parse(), a.answer(), a.brand(), a.enrich())
	add("automate", a.batches(), a.monitors())
	add("account", a.usage(), a.logs(), a.webhooks(), a.browser(), a.feedback())
	add("setup", a.login(), a.logout(), a.status(true), a.status(false), a.setup(true), a.setup(false), a.env(), a.doctor(), a.mcp())
	root.AddCommand(a.instructions(), a.update(), a.uninstall())
	root.AddCommand(command("version", "Show the installed version", 0, 0, func(*cobra.Command, []string) error {
		return a.report(object{"version": a.version}, "context-dev "+a.version)
	}))
	root.AddCommand(command("schema [command]", "Print machine-readable commands, flags and API schemas", 0, 2, func(_ *cobra.Command, args []string) error {
		c, rest, e := root.Find(args)
		if e != nil || len(rest) > 0 {
			return invalid("Unknown command. Try context-dev schema")
		}
		result := describe(c)
		if key := c.Annotations["operation"]; key != "" {
			operation, components, err := operationSchema(key)
			if err != nil {
				return err
			}
			result["operation"] = operation
			result["components"] = components
			for _, alt := range strings.Fields(c.Annotations["variants"]) {
				op, defs, err := operationSchema(alt)
				if err != nil {
					return err
				}
				if result["variants"] == nil {
					result["variants"] = object{}
				}
				obj(result["variants"])[alt] = op
				for k, v := range obj(defs["schemas"]) {
					obj(components["schemas"])[k] = v
				}
			}
			result["preview"] = "--dry-run validates locally and reports anonymous_allowed without reading credentials."
		}
		result["version"] = 1
		result["exit_codes"] = object{"0": "success", "1": "runtime", "2": "invalid input", "3": "authentication or permission", "4": "rate or credit limit", "5": "partial", "130": "interrupted"}
		return json.NewEncoder(a.out).Encode(result)
	}))
	var all bool
	help := command("help [command]", "Show examples and flags, or list every command with --all", 0, 3, func(_ *cobra.Command, args []string) error {
		c, rest, e := root.Find(args)
		if e != nil || len(rest) > 0 {
			return invalid("Unknown command")
		}
		if !all {
			return c.Help()
		}
		var walk func(*cobra.Command)
		walk = func(cmd *cobra.Command) {
			if cmd.Runnable() {
				cmd.InitDefaultHelpFlag()
				fmt.Fprintf(a.out, "%-48s %s\n", cmd.UseLine(), cmd.Short)
			}
			for _, sub := range cmd.Commands() {
				if !sub.Hidden {
					walk(sub)
				}
			}
		}
		walk(c)
		return nil
	})
	help.Flags().BoolVar(&all, "all", false, "List all commands")
	root.SetHelpCommand(help)
	defaultHelp := root.HelpFunc()
	root.SetHelpFunc(func(c *cobra.Command, args []string) {
		if c != root {
			defaultHelp(c, args)
			return
		}
		fmt.Fprintln(a.out, root.Long)
		for _, group := range []struct{ title, commands string }{
			{"Web and data", "search scrape pack map crawl parse answer brand enrich"},
			{"Automation", "batches monitors"},
			{"Account and debugging", "usage logs webhooks browser feedback"},
		} {
			fmt.Fprintln(a.out, "\n"+group.title)
			for _, name := range strings.Fields(group.commands) {
				cmd, _, _ := root.Find([]string{name})
				use := cmd.Use
				switch name {
				case "browser":
					use = "browser profiles"
				case "usage":
					use += " [history]"
				case "batches", "monitors", "logs", "webhooks":
					use += " [action]"
				}
				fmt.Fprintf(a.out, "  %-21s%s\n", use, cmd.Short)
			}
		}
		fmt.Fprintln(a.out, "\nSign-in and setup   login  whoami  logout  status  init  setup  env  mcp  doctor")
		fmt.Fprintln(a.out, "CLI tools           schema  help  completion  version  update  uninstall")
		fmt.Fprintln(a.out, "\nUse context-dev COMMAND --help for flags, help --all for the full list.")
		fmt.Fprintln(a.out, "Preview requests with --dry-run. Use --agent for bounded JSON and no prompts.")
		fmt.Fprintln(a.out, "\nFor agents")
		fmt.Fprintln(a.out, "  context-dev instructions   Offline guide to setup, access and spending")
		fmt.Fprintln(a.out, "  --agent, --json, --jsonl or --no-input skip prompts. Use --max-credits to cap estimates.")
	})
	return root
}

// Include only the transitive closure of references for this operation. A
// usage query shouldn't consume an agent's budget with every scrape schema.
func operationSchema(key string) (object, object, error) {
	var spec object
	if err := json.Unmarshal(contract, &spec); err != nil {
		return nil, nil, err
	}
	op := obj(obj(spec["operations"])[key])
	schemas := obj(obj(spec["components"])["schemas"])
	used := object{}
	var visit func(any)
	visit = func(value any) {
		switch v := value.(type) {
		case object:
			if name, ok := strings.CutPrefix(stringVal(v["$ref"]), "#/components/schemas/"); ok {
				if _, seen := used[name]; !seen {
					used[name] = schemas[name]
					visit(used[name])
				}
			}
			for _, child := range v {
				visit(child)
			}
		case []any:
			for _, child := range v {
				visit(child)
			}
		}
	}
	visit(op)
	return op, object{"schemas": used}, nil
}

func describe(c *cobra.Command) object {
	flags := object{}
	visit := func(f *pflag.Flag) {
		if !f.Hidden {
			info := object{"type": f.Value.Type(), "default": f.DefValue, "description": f.Usage}
			if f.Shorthand != "" {
				info["shorthand"] = f.Shorthand
			}
			flags[f.Name] = info
		}
	}
	// Cobra otherwise initializes these only on the command being executed.
	c.InitDefaultHelpFlag()
	c.InitDefaultVersionFlag()
	c.LocalFlags().VisitAll(visit)
	c.InheritedFlags().VisitAll(visit)
	children := []object{}
	for _, sub := range c.Commands() {
		if !sub.Hidden {
			children = append(children, describe(sub))
		}
	}
	return object{
		"command": c.CommandPath(), "usage": c.UseLine(), "description": c.Short, "examples": c.Example,
		"runnable": c.Runnable(), "supports_dry_run": c.Annotations["preview"] == "yes",
		"data_command": c.Annotations["data"] == "yes", "flags": flags, "commands": children,
	}
}
func (a *application) report(v any, human string) error {
	if a.opts.json || a.opts.lines || a.opts.agent {
		return json.NewEncoder(a.out).Encode(v)
	}
	_, err := fmt.Fprintln(a.out, clean(human))
	return err
}
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' || (r >= 32 && (r < 127 || r > 159)) {
			return r
		}
		return -1
	}, s)
}
