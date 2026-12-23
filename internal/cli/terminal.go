package cli

import (
	"io"
	"os"
	"strings"
	"time"

	"golang.org/x/term"
)

// display is a terminal that switches to raw mode on open and back on close.
type display struct {
	out   io.Writer
	keys  <-chan string
	size  func() (cols, rows int)
	tick  time.Duration
	full  bool // 24-bit color
	open  func() error
	close func()
}

// findDisplay returns nil when plain prompts fit better: redirected output,
// NO_COLOR or a dumb terminal. It leaves the terminal and its input alone.
func (a *application) findDisplay() *display {
	if a.testDisplay != nil {
		return a.testDisplay()
	}
	in, ok := a.in.(*os.File)
	out, isFile := a.stderr.(*os.File)
	if !ok || !isFile || !a.terminal || os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" ||
		!term.IsTerminal(int(in.Fd())) || !term.IsTerminal(int(out.Fd())) {
		return nil
	}
	keys := make(chan string)
	restore := func() {}
	color := os.Getenv("COLORTERM")
	return &display{
		out: out, keys: keys, tick: 80 * time.Millisecond, full: color == "truecolor" || color == "24bit",
		size: func() (int, int) {
			cols, rows, err := term.GetSize(int(out.Fd()))
			if err != nil {
				return 0, 0
			}
			return cols, rows
		},
		open: func() error {
			resetOutput, err := enableEscapes(out)
			if err != nil {
				return err
			}
			previous, err := term.MakeRaw(int(in.Fd()))
			if err != nil {
				resetOutput()
				return err
			}
			_, _ = io.WriteString(out, "\x1b[?25l")
			restore = func() {
				restore = func() {}
				_, _ = io.WriteString(out, "\x1b[0m\x1b[?25h")
				_ = term.Restore(int(in.Fd()), previous)
				resetOutput()
			}
			// This reader outlives the display, blocked on its last read. Once a
			// display opens, nothing else in the process may read standard input.
			go func() {
				defer close(keys)
				buf := make([]byte, 64)
				for {
					n, err := in.Read(buf)
					for _, key := range splitKeys(string(buf[:n])) {
						keys <- key
					}
					if err != nil {
						return
					}
				}
			}()
			return nil
		},
		close: func() { restore() },
	}
}

// splitKeys separates keys that arrive in one read, such as held arrows.
func splitKeys(s string) []string {
	var keys []string
	for len(s) > 0 {
		n := 1
		if len(s) > 2 && s[0] == 0x1b && (s[1] == '[' || s[1] == 'O') {
			n = 3
			if i := strings.IndexFunc(s[2:], func(r rune) bool { return r >= '@' && r <= '~' }); i >= 0 {
				n = 3 + i
			}
		}
		keys = append(keys, s[:n])
		s = s[n:]
	}
	return keys
}

// columns is a safe upper bound on the width of a character in a file name.
func columns(r rune) int {
	if r >= 0x1100 && r <= 0x115f || r >= 0x2e80 && r <= 0xd7a3 || r >= 0xf900 && r <= 0xfaff || r >= 0xfe30 && r <= 0xff60 || r >= 0x1f300 {
		return 2
	}
	return 1
}

// wrap splits plain text into lines of at most width columns.
func wrap(text string, width int) []string {
	lines, used := []string{""}, 0
	for _, r := range text {
		if r == '\n' || r == '\t' {
			r = ' '
		}
		if used+columns(r) > width {
			lines, used = append(lines, ""), 0
		}
		lines[len(lines)-1] += string(r)
		used += columns(r)
	}
	return lines
}

// clip shortens a styled line to a number of columns. Escape sequences take none.
func clip(line string, width int) string {
	var b strings.Builder
	escape := false
	for _, r := range line {
		switch {
		case r == 0x1b:
			escape = true
		case escape:
			escape = r != 'm'
		case width < columns(r):
			width = 0
			continue // Keep later escapes so styles still close.
		default:
			width -= columns(r)
		}
		b.WriteRune(r)
	}
	return b.String()
}
