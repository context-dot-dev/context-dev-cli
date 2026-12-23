package cli

import (
	"io"
	"os"
	"strings"
	"time"

	"golang.org/x/term"
)

// display is a terminal in raw mode. Closing it restores the previous mode.
type display struct {
	out   io.Writer
	keys  <-chan string
	size  func() (cols, rows int)
	tick  time.Duration
	full  bool // 24-bit color
	close func()
}

// openDisplay returns nil when plain prompts fit better: redirected output,
// NO_COLOR, a dumb terminal or a console without escape sequences.
func (a *application) openDisplay() *display {
	if a.testDisplay != nil {
		return a.testDisplay()
	}
	in, ok := a.in.(*os.File)
	out, isFile := a.stderr.(*os.File)
	if !ok || !isFile || !a.terminal || os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" ||
		!term.IsTerminal(int(in.Fd())) || !term.IsTerminal(int(out.Fd())) {
		return nil
	}
	resetOutput, err := enableEscapes(out)
	if err != nil {
		return nil
	}
	previous, err := term.MakeRaw(int(in.Fd()))
	if err != nil {
		resetOutput()
		return nil
	}
	_, _ = io.WriteString(out, "\x1b[?25l")
	keys := make(chan string)
	// This reader outlives the display, blocked on its last read. Nothing
	// later in the process reads standard input.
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
	color := os.Getenv("COLORTERM")
	closed := false
	return &display{
		out: out, keys: keys, tick: 80 * time.Millisecond, full: color == "truecolor" || color == "24bit",
		size: func() (int, int) {
			cols, rows, err := term.GetSize(int(out.Fd()))
			if err != nil {
				return 0, 0
			}
			return cols, rows
		},
		close: func() {
			if closed {
				return
			}
			closed = true
			_, _ = io.WriteString(out, "\x1b[0m\x1b[?25h")
			_ = term.Restore(int(in.Fd()), previous)
			resetOutput()
		},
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

// clip shortens a styled line to a number of columns. Every glyph we draw is
// one column wide and escape sequences take none.
func clip(line string, width int) string {
	var b strings.Builder
	escape := false
	for _, r := range line {
		switch {
		case r == 0x1b:
			escape = true
		case escape:
			escape = r != 'm'
		case width == 0:
			continue // Keep later escapes so styles still close.
		default:
			width--
		}
		b.WriteRune(r)
	}
	return b.String()
}
