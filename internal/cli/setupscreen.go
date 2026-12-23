package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	sampleQuery = "Stripe webhook retries"

	styleReset = "\x1b[0m"
	styleBold  = "\x1b[1m"
	styleDim   = "\x1b[2m"
	styleBlue  = "\x1b[38;5;69m"
	styleGreen = "\x1b[38;5;78m"
	styleAmber = "\x1b[38;5;214m"
)

var clientLabels = map[string]string{
	"claude-code": "Claude Code", "codex": "Codex", "cursor": "Cursor", "gemini": "Gemini CLI", "opencode": "OpenCode",
	"copilot": "GitHub Copilot", "windsurf": "Windsurf", "openclaw": "OpenClaw", "hermes": "Hermes", "pi": "Pi", "agy": "Antigravity CLI",
	"goose": "Goose", "cline": "Cline",
}

type setupRow struct {
	client        string // Empty for the PATH row.
	label, note   string
	files         []string // What d shows.
	skills, rules int      // Files this row still has to change.
	blocked, on   bool
	shell         []entry
}

type setupStage int

const (
	stagePick setupStage = iota
	stageWork
	stageDone
)

// setupScreen is one page that replaces itself in place: pick agents, apply,
// then a first thing to try. Pressing Enter approves the files it lists.
type setupScreen struct {
	*display
	version, binary string
	rows            []setupRow
	stage           setupStage
	files           bool // List every file under its row.
	pendingShell    bool
	search, signIn  bool
	cursor, top     int // The selected row and the first visible line.
	frame           int
	armed           int // Keys pressed before this frame are ignored.
	rest            int // Motion stops here until the next key.
	settled         bool
	drawn           int // Size of the last frame and its window.
	cols, height    int
}

func dim(s string) string  { return styleDim + s + styleReset }
func bold(s string) string { return styleBold + s + styleReset }
func blue(s string) string { return styleBlue + s + styleReset }

func count(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

func tilde(home, path string) string {
	if rel, err := filepath.Rel(home, path); err == nil && filepath.IsLocal(rel) {
		return "~" + string(filepath.Separator) + rel
	}
	return path
}

// newSetupScreen returns nil when setup should use plain prompts.
func (a *application) newSetupScreen() (*setupScreen, error) {
	d := a.findDisplay()
	if d == nil {
		return nil, nil
	}
	s := &setupScreen{display: d, version: a.version}
	if err := s.load(); err != nil {
		return nil, err
	}
	s.enter(stagePick)
	// Decide before opening. Plain prompts need the input untouched.
	if cols, rows := d.size(); cols < 52 || rows <= pickFrame+max(1, len(s.rows)) || d.open() != nil {
		return nil, nil
	}
	return s, nil
}

func (s *setupScreen) load() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	install, err := planInstall(false)
	if err != nil {
		return err
	}
	s.binary = tilde(home, install.target)
	if s.rows, err = planAgents(home, detectedClients(home)); err != nil {
		return err
	}
	shell, pending := shellEntries(home)
	s.pendingShell = pending
	if len(shell) > 0 {
		row := setupRow{label: "Add context-dev to PATH", on: true, shell: shell}
		for _, item := range shell {
			row.files = append(row.files, clean(tilde(home, item.Path)))
		}
		row.note = row.files[0]
		if len(shell) > 1 {
			row.note = count(len(shell), "shell profile")
		}
		row.files = append(row.files, shellLine(shell[0].Path))
		s.rows = append(s.rows, row)
	}
	return nil
}

// planAgents plans each agent alone, so one unusual file can't hide or
// stop the others. The selection is planned again as a whole before writing.
func planAgents(home string, names []string) (rows []setupRow, err error) {
	state, err := readState()
	if err != nil {
		return nil, err
	}
	for _, name := range names {
		flags := setupFlags{clients: []string{name}, scope: "user"}
		items, _, err := targets("init", flags, state)
		if err != nil {
			return nil, err
		}
		row := setupRow{client: name, label: clientLabels[name], note: "skill", on: true}
		for _, item := range items {
			row.files = append(row.files, clean(tilde(home, item.Path)))
			if item.Kind == "rule" {
				row.note = "skill + routing note"
			}
		}
		changes, err := prepare(maps.Clone(state), items, false)
		for _, ch := range changes {
			if err == nil && !bytes.Equal(ch.before, ch.after) && !canReplace(ch.Path) {
				err = fmt.Errorf("%s is read-only", ch.Path)
			}
		}
		if err != nil {
			row.on, row.blocked, row.note = false, true, "needs a look first"
			row.files = []string{strings.ReplaceAll(clean(err.Error()), home, "~")}
			changes = nil
		} else if len(changes) == 0 {
			row.note = "already set up"
		}
		for _, ch := range changes {
			if ch.Kind == "rule" {
				row.rules++
			} else {
				row.skills++
			}
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func (s *setupScreen) enter(stage setupStage) {
	s.stage = stage
	// Keys typed ahead must not approve a plan nobody has seen. The key hints
	// appear once keys count.
	s.armed = s.frame + 3
	s.rest = s.frame + 2*sweepFrames
}

// settle leaves a finished frame in the scrollback: the whole logo and no key
// hints, however quickly someone answered.
func (s *setupScreen) settle() {
	s.settled = true
	s.frame = max(s.frame, sweepFrames-1)
	s.draw()
}

func (s *setupScreen) agents() []string {
	var names []string
	for _, r := range s.rows {
		if r.on && r.client != "" {
			names = append(names, r.client)
		}
	}
	return names
}

func (s *setupScreen) shell() []entry {
	for _, r := range s.rows {
		if r.on && r.shell != nil {
			return r.shell
		}
	}
	return nil
}

func (s *setupScreen) summary() string {
	skills, rules := 0, 0
	for _, r := range s.rows {
		if r.on {
			skills, rules = skills+r.skills, rules+r.rules
		}
	}
	switch {
	case len(s.agents()) == 0:
		return "CLI only. Add agents later with setup."
	case skills+rules == 0:
		return "Your agents are already set up."
	case rules == 0:
		return "Adds a skill to " + count(skills, "agent") + "."
	case skills == 0:
		return "Updates the note in " + count(rules, "config") + "."
	}
	return "Adds a skill to " + count(skills, "agent") + ", a note to " + count(rules, "config") + "."
}

// pickFrame counts the fixed lines around the rows while picking.
const pickFrame = 10

// list draws the rows. spans holds the first and past-the-end line of each one.
func (s *setupScreen) list(width int) (lines []string, spans [][2]int) {
	picking := s.stage == stagePick
	detail := func(indent, text string) {
		for _, line := range wrap(text, width-len(indent)) {
			lines = append(lines, indent+dim(line))
		}
	}
	if s.files && picking {
		detail("    ", "CLI  "+s.binary)
	}
	for i, r := range s.rows {
		if !picking && !r.on {
			continue
		}
		start := len(lines)
		if i == 0 {
			start = 0 // The CLI path belongs to the first row.
		}
		pointer, mark, label, note := "  ", dim("◻"), r.label, dim(r.note)
		switch {
		case s.stage == stageDone:
			mark = styleGreen + "✓" + styleReset
		case s.stage == stageWork:
			mark = blue("▒")
		case r.blocked:
			mark = dim("–")
		case r.on:
			mark = blue("◼")
		}
		if r.blocked && picking {
			note = styleAmber + r.note + styleReset
		}
		pad := strings.Repeat(" ", max(1, 24-len(label)))
		if picking && i == s.cursor {
			pointer, label = blue("❯ "), bold(label)
		}
		lines = append(lines, pointer+mark+" "+label+pad+note)
		if picking && (s.files || r.blocked && i == s.cursor) {
			for _, file := range r.files {
				detail("      ", file)
			}
		}
		spans = append(spans, [2]int{start, len(lines)})
	}
	return lines, spans
}

// layout splits the window between the logo and the panel.
func layout(cols, height int) (width, room int) {
	width = cols - 3
	if cols >= 80 {
		width -= logoWidth + 1
	}
	return width, max(1, height-1-pickFrame)
}

// move selects the next row. A row taller than the window scrolls line by line
// first, so every file can be read before approving.
func (s *setupScreen) move(step int) {
	width, room := layout(s.size())
	_, spans := s.list(width)
	if len(spans) == 0 {
		return
	}
	row := spans[s.cursor]
	switch {
	case step > 0 && row[1] > s.top+room:
		s.top++
	case step < 0 && row[0] < s.top:
		s.top--
	default:
		s.cursor = (s.cursor + step + len(spans)) % len(spans)
		s.reveal(step)
	}
}

// reveal scrolls the selected row into view, starting from the side it was
// entered from.
func (s *setupScreen) reveal(step int) {
	width, room := layout(s.size())
	lines, spans := s.list(width)
	if len(spans) > 0 {
		row := spans[s.cursor]
		if row[0] < s.top || row[1] > s.top+room {
			if s.top = min(row[0], row[1]-room); step < 0 {
				s.top = max(row[0], row[1]-room)
			}
		}
	}
	s.top = max(0, min(s.top, len(lines)-room))
}

func (s *setupScreen) panel(width, room int) []string {
	lines := []string{"", bold("Context.dev CLI") + dim("  "+s.version), dim("Search, read and monitor the web"), ""}
	switch s.stage {
	case stagePick:
		title := "Set up the agents on this computer"
		if len(s.rows) == 0 || s.rows[0].client == "" {
			title = "Install the CLI. No agents found yet."
		}
		lines = append(lines, bold(title))
	case stageWork:
		lines = append(lines, bold("Setting up"))
	case stageDone:
		lines = append(lines, styleGreen+"✓ "+styleReset+bold("Ready"))
	}
	rows, _ := s.list(width)
	more := ""
	if hidden := len(rows) - room; hidden > 0 && s.stage == stagePick {
		top := min(s.top, hidden)
		rows, more = rows[top:top+room], dim("    ↑↓ for "+count(hidden, "more line"))
	}
	lines = append(append(lines, rows...), more)
	hint := func(pairs ...string) string {
		var parts []string
		for i := 0; i < len(pairs); i += 2 {
			parts = append(parts, bold(pairs[i])+dim(" "+pairs[i+1]))
		}
		if s.frame < s.armed || s.settled {
			return ""
		}
		return strings.Join(parts, "  ")
	}
	switch s.stage {
	case stagePick:
		lines = append(lines, dim(s.summary()), dim("Built-in web tools stay on. Undo any time."), "",
			hint("enter", "install", "space", "toggle", "d", "files", "q", "quit"))
	case stageDone:
		if len(s.agents()) > 0 {
			lines = append(lines, "In a new agent session, ask:", blue("“Read Stripe’s webhook docs and explain retries”"))
		} else {
			lines = append(lines, "Try it from your terminal:", blue(`context-dev search "`+sampleQuery+`"`))
		}
		if s.pendingShell || len(s.shell()) > 0 {
			lines = append(lines, dim("Open a new terminal to use context-dev there."))
		}
		var keys []string
		if s.search {
			keys = append(keys, "enter", "try a free search")
		}
		if s.signIn {
			keys = append(keys, "s", "sign in")
		}
		if len(keys) > 0 {
			lines = append(lines, "", hint(append(keys, "q", "finish")...))
		}
	}
	return lines
}

func (s *setupScreen) render(cols, height int) []string {
	lines := s.panel(layout(cols, height))
	colors := logo256
	if s.full {
		colors = logoTrueColor
	}
	indent := "  "
	if cols >= 80 {
		// The logo starts level with the title.
		art := append([]string{""}, logoRows(s.frame, colors)...)
		blank := strings.Repeat(" ", logoWidth)
		for len(lines) < len(art) {
			lines = append(lines, "")
		}
		for i, line := range lines {
			left := blank
			if i > 0 && i < len(art) {
				left = art[i]
			}
			lines[i] = " " + left + "  " + line
		}
	} else {
		for i := range lines {
			lines[i] = indent + lines[i]
		}
	}
	for i := range lines {
		lines[i] = clip(lines[i], cols-1)
	}
	// A frame taller than the window would scroll and leave copies behind.
	if len(lines) >= height {
		lines = lines[len(lines)-height+1:]
	}
	return lines
}

func (s *setupScreen) draw() {
	cols, height := s.size()
	if cols < 20 || height < 4 {
		return
	}
	if s.stage == stagePick && (cols != s.cols || height != s.height) {
		s.reveal(1)
	}
	var b strings.Builder
	b.WriteString("\x1b[?2026h") // Show the frame at once where supported.
	if s.drawn > 0 && cols >= s.cols {
		fmt.Fprintf(&b, "\x1b[%dA", s.drawn)
	}
	lines := s.render(cols, height)
	for _, line := range lines {
		b.WriteString("\r" + line + "\x1b[K\r\n")
	}
	b.WriteString("\x1b[J\x1b[?2026l")
	s.drawn, s.cols, s.height = len(lines), cols, height
	_, _ = io.WriteString(s.out, b.String())
}

// next animates until a key arrives. It returns io.EOF when input closes.
func (s *setupScreen) next(ctx context.Context) (string, error) {
	tick := time.NewTicker(s.tick)
	defer tick.Stop()
	s.draw()
	for {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case key, ok := <-s.keys:
			if !ok {
				return "", io.EOF
			}
			if s.frame < s.armed && key != "\x03" {
				continue
			}
			s.rest = max(s.rest, s.frame+sweepFrames)
			return key, nil
		case <-tick.C:
			if s.frame < s.rest {
				s.frame++
				s.draw()
			}
		}
	}
}

// watch cancels the returned context on Ctrl-C while no page is reading keys.
// Raw mode delivers it as a key instead of a signal. Other keys are dropped.
// After stop returns, keys go to the next page again.
func (s *setupScreen) watch(ctx context.Context) (work context.Context, stop func()) {
	work, cancel := context.WithCancel(ctx)
	quit, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-quit:
				return
			case key, ok := <-s.keys:
				if key == "\x03" {
					cancel()
				}
				if !ok || key == "\x03" {
					return
				}
			}
		}
	}()
	return work, sync.OnceFunc(func() {
		close(quit)
		<-done
		cancel()
	})
}

func (s *setupScreen) pick(ctx context.Context) (bool, error) {
	for {
		key, err := s.next(ctx)
		if errors.Is(err, io.EOF) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		switch key {
		case "\x1b[A", "\x1bOA", "k":
			s.move(-1)
		case "\x1b[B", "\x1bOB", "j":
			s.move(1)
		case " ":
			// One blocked agent would stop setup for all the others.
			if len(s.rows) > 0 && !s.rows[s.cursor].blocked {
				s.rows[s.cursor].on = !s.rows[s.cursor].on
			}
		case "d":
			s.files = !s.files
			s.reveal(1)
		case "q", "\x1b":
			s.settle()
			return false, nil
		case "\x03":
			s.settle()
			return false, problem(130, "INTERRUPTED", "Operation interrupted")
		case "\r", "\n":
			s.enter(stageWork)
			s.draw()
			return true, nil
		}
	}
}

// finish shows the result and returns the chosen follow-up, if any.
func (s *setupScreen) finish(ctx context.Context) (string, error) {
	s.enter(stageDone)
	defer s.settle()
	if !s.search && !s.signIn {
		return "", nil
	}
	for {
		key, err := s.next(ctx)
		if errors.Is(err, io.EOF) {
			return "", nil
		}
		if err != nil {
			return "", err
		}
		switch {
		case s.search && (key == "\r" || key == "\n"):
			return "search", nil
		case s.signIn && key == "s":
			return "sign-in", nil
		case key == "q", key == "\x1b", key == "\x03":
			return "", nil
		}
	}
}

// finishSetup runs after every file is in place, so nothing here can fail setup.
func (a *application) finishSetup(ctx context.Context, s *setupScreen, install *binaryPlan, flags setupFlags) error {
	legacy := legacySearch()
	s.search = !flags.offline && !legacy
	s.signIn = !flags.offline && a.canSignIn()
	action, err := s.finish(ctx)
	s.close()
	if err != nil {
		return err
	}
	fmt.Fprintln(a.stderr)
	if len(s.shell()) == 0 && !s.pendingShell && !onPath() {
		fmt.Fprintln(a.stderr, install.pathHelp())
	}
	if legacy {
		fmt.Fprintln(a.stderr, legacyNotice)
	}
	switch action {
	case "search":
		fmt.Fprintf(a.stderr, "$ context-dev search %q -n 3 --urls --anonymous\n", sampleQuery)
		sample := *a
		sample.opts.anonymous, sample.opts.profile = true, ""
		if err := sample.runData(ctx, "search", object{"query": sampleQuery, "index": object{"id": "web"}, "limit": 3}, true); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			fmt.Fprintf(a.stderr, "The search didn't finish. %s Setup is complete.\n", clean(err.Error()))
		}
		if s.signIn {
			fmt.Fprintln(a.stderr, "\nFor more indexes and formats, run "+a.loginHint(""))
		}
	case "sign-in":
		return a.optionalSignIn(ctx)
	}
	return nil
}
