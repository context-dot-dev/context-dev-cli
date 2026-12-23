package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

const (
	keyVariable = "CONTEXT_DEV_API_KEY"
	keysPage    = "https://www.context.dev/dashboard/api-keys"
)

var (
	// These characters need no quoting in any dotenv parser or shell.
	apiKeyShape = regexp.MustCompile(`^[A-Za-z0-9_.-]{16,512}$`)
	assignment  = regexp.MustCompile(`^[ \t]*(?:export[ \t]+)?([A-Za-z0-9_.-]+)[ \t]*=[ \t]*`)
)

func (a *application) env() *cobra.Command {
	var file string
	var stdin, overwrite bool
	c := command("env", "Save an API key to your app's .env file without showing it", 0, 0, func(c *cobra.Command, _ []string) error {
		if a.opts.anonymous || a.opts.profile != "" {
			return invalid("env saves an API key, so it cannot use --anonymous or a --profile login")
		}
		return a.saveKey(c.Context(), file, stdin, overwrite)
	})
	c.Annotations = map[string]string{"preview": "yes"}
	c.Long = c.Short + ".\nUses CONTEXT_DEV_API_KEY from your shell, or asks you to paste a key from\n" + keysPage + ".\nIn a Git repository the file must be ignored, so env adds it to .gitignore when needed."
	c.Example = "  context-dev env\n  context-dev env --file .env.local\n  context-dev env --stdin < key.txt"
	f := c.Flags()
	f.StringVar(&file, "file", ".env", "Environment file to update")
	f.BoolVar(&stdin, "stdin", false, "Read the key from standard input")
	f.BoolVar(&overwrite, "overwrite", false, "Replace a key that is already in the file")
	return c
}

func (a *application) saveKey(ctx context.Context, file string, stdin, overwrite bool) error {
	path, err := filepath.Abs(file)
	if err != nil {
		return err
	}
	if info, err := os.Stat(filepath.Dir(path)); err != nil || !info.IsDir() {
		return invalid("No folder at %s", filepath.Dir(path))
	}
	before, mode, existed, err := inspectFile(path)
	if err != nil {
		var unsafe *unsafeFileError
		if errors.As(err, &unsafe) && unsafe.mode&os.ModeSymlink != 0 {
			return invalid("%s is a symlink. Pass --file with the file it points to", file)
		}
		return err
	}
	matches := findSettings(before, keyVariable)
	if len(matches) > 1 {
		return invalid("%s sets %s more than once. Remove the extra lines first", file, keyVariable)
	}
	present := len(matches) == 1 && !emptyValue(before[matches[0].value:matches[0].end])

	repo := inspectRepository(ctx, path)
	if repo.tracked {
		return invalid("%s is tracked by Git, so a key saved there would be committed. Choose an ignored file with --file", file)
	}
	report := object{"file": path, "present": present, "saved": false}
	var plan []string
	var ignore *change
	if repo.found && !repo.ignored {
		if ignore, err = planIgnore(repo.root, path); err != nil {
			return err
		}
		report["gitignore"] = ignore.Path
		plan = append(plan, "Add "+file+" to "+ignore.Path)
	}
	write := !present || overwrite
	if write {
		plan = append([]string{"Save " + keyVariable + " to " + path}, plan...)
	} else {
		plan = append([]string{file + " already has " + keyVariable + ". Use --overwrite to replace it."}, plan...)
	}
	// The file holds a secret, so other users on this computer lose access.
	private := mode &^ 0077
	expose := existed && private != mode && runtime.GOOS != "windows"
	if expose {
		plan = append(plan, "Make "+file+" readable only by you")
	}
	if a.opts.dryRun {
		return a.report(object{"dry_run": true, "file": path, "present": present, "plan": plan}, strings.Join(plan, "\n"))
	}

	var key string
	if write {
		source := ""
		if key, source, err = a.findKey(ctx, stdin); err != nil {
			return err
		}
		if !apiKeyShape.MatchString(key) {
			return invalid("That doesn't look like a Context.dev API key. Nothing was saved. Copy one from %s", keysPage)
		}
		checked, err := a.checkKey(ctx, key)
		if err != nil {
			return err
		}
		report["source"], report["verified"] = source, checked
	}
	// The ignore rule goes first, so the key is never in a file Git would add.
	if ignore != nil {
		if err := ignore.apply(); err != nil {
			return err
		}
		if !inspectRepository(ctx, path).ignored {
			return errors.Join(invalid("Another rule keeps %s visible to Git. Nothing was saved. Ignore it first or choose another --file", file), ignore.rollback())
		}
	}
	var lines []string
	if write {
		after := setKey(before, key)
		if err := (change{entry: entry{Path: path}, before: before, after: after, mode: private, existed: existed}).apply(); err != nil {
			return err
		}
		report["saved"], report["present"] = true, true
		lines = append(lines, "Saved "+keyVariable+" to "+file+".")
		if report["verified"] != true {
			lines = append(lines, "The key couldn't be checked with Context.dev. Try a request before you rely on it.")
		}
	} else {
		lines = append(lines, plan[0])
	}
	if expose {
		// A file whose contents didn't change was not rewritten above.
		if err := os.Chmod(path, private); err != nil {
			return fmt.Errorf("%s holds a key that other users on this computer can read. Fix its permissions: %w", file, err)
		}
		report["permissions"] = fmt.Sprintf("%04o", private)
		lines = append(lines, "Only you can read "+file+" now.")
	}
	if ignore != nil {
		lines = append(lines, "Added "+file+" to "+ignore.Path+".")
	}
	if repo.unknown {
		report["git_checked"] = false
		lines = append(lines, "Git couldn't be checked. Make sure "+file+" is ignored before you commit.")
	}
	return a.report(report, strings.Join(lines, "\n"))
}

func (a *application) findKey(ctx context.Context, stdin bool) (key, source string, err error) {
	if stdin {
		b, err := readInput(ctx, a.in, 4096)
		if err != nil {
			return "", "", err
		}
		return strings.TrimSpace(string(b)), "stdin", nil
	}
	if key := strings.TrimSpace(os.Getenv(keyVariable)); key != "" {
		return key, "environment", nil
	}
	if !a.interactive {
		f := problem(3, "API_KEY_REQUIRED", "No API key to save. Create one at "+keysPage+", then run context-dev env in your own terminal and paste it there.")
		f.NextCommand = "context-dev env"
		return "", "", f
	}
	fmt.Fprint(a.stderr, "Create or copy a key at "+keysPage+"\nPaste it here (hidden): ")
	key, err = a.readSecret(ctx)
	fmt.Fprintln(a.stderr)
	if err != nil {
		return "", "", err
	}
	return strings.TrimSpace(key), "prompt", nil
}

// readSecret restores echo when interrupted, because the read itself can't be cancelled.
func readSecret(ctx context.Context) (string, error) {
	fd := int(os.Stdin.Fd())
	state, err := term.GetState(fd)
	if err != nil {
		return "", err
	}
	type result struct {
		key []byte
		err error
	}
	done := make(chan result, 1)
	go func() {
		key, err := term.ReadPassword(fd)
		done <- result{key, err}
	}()
	select {
	case r := <-done:
		return string(r.key), r.err
	case <-ctx.Done():
		_ = term.Restore(fd, state)
		return "", ctx.Err()
	}
}

// checkKey asks for the free usage summary. Only a rejected key is an error.
// A restricted key may be refused this endpoint and still be valid.
func (a *application) checkKey(ctx context.Context, key string) (bool, error) {
	if a.customBase() {
		return false, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	_, status, _ := a.send(ctx, routes["usage"], object{}, key)
	if status == http.StatusUnauthorized {
		return false, problem(3, "API_KEY_REJECTED", "Context.dev rejected this key. Nothing was saved. Copy an active key from "+keysPage+".")
	}
	return status == http.StatusOK || status == http.StatusForbidden, nil
}

func emptyValue(raw []byte) bool {
	value := bytes.TrimSpace(raw)
	if size := quotedLength(value); size > 0 {
		// Only a comment may follow the closing quote.
		rest := bytes.TrimSpace(value[size:])
		return len(bytes.TrimSpace(value[1:size-1])) == 0 && (len(rest) == 0 || rest[0] == '#')
	}
	return len(value) == 0 || value[0] == '#'
}

func lineEnding(b []byte) string {
	if bytes.Contains(b, []byte("\r\n")) {
		return "\r\n"
	}
	return "\n"
}

// appendLine keeps the file's own line endings and never joins two lines.
func appendLine(b []byte, line string) []byte {
	end := lineEnding(b)
	out := bytes.Clone(b)
	if len(out) > 0 && !bytes.HasSuffix(out, []byte("\n")) {
		out = append(out, end...)
	}
	return append(out, line+end...)
}

// setting locates one assignment. The end excludes the line break.
type setting struct{ name, value, end int }

// findSettings skips over quoted values, which can span lines and contain text
// that looks like another assignment.
func findSettings(b []byte, name string) (found []setting) {
	for start := 0; start < len(b); {
		at := assignment.FindSubmatchIndex(b[start:])
		scan := start
		if at != nil {
			scan = start + at[1]
			if size := quotedLength(b[scan:]); size > 0 {
				scan += size
			}
		}
		end := len(b)
		if i := bytes.IndexByte(b[scan:], '\n'); i >= 0 {
			end = scan + i
		}
		if at != nil && string(b[start+at[2]:start+at[3]]) == name {
			last := end
			if last > start && b[last-1] == '\r' {
				last--
			}
			found = append(found, setting{start + at[2], min(start+at[1], last), last})
		}
		start = end + 1
	}
	return found
}

// quotedLength measures a leading quoted value. Without a closing quote the
// value is plain text that ends with its line, as dotenv parsers treat it.
func quotedLength(b []byte) int {
	if len(b) == 0 || !bytes.ContainsRune([]byte("\"'`"), rune(b[0])) {
		return 0
	}
	for i := 1; i < len(b); i++ {
		switch b[i] {
		case '\\':
			i++
		case b[0]:
			return i + 1
		}
	}
	return 0
}

func setKey(b []byte, key string) []byte {
	found := findSettings(b, keyVariable)
	if len(found) == 0 {
		return appendLine(b, keyVariable+"="+key)
	}
	out := bytes.Clone(b[:found[0].name])
	out = append(out, keyVariable+"="+key...)
	return append(out, b[found[0].end:]...)
}

type repository struct {
	root                             string
	found, tracked, ignored, unknown bool
}

func inspectRepository(ctx context.Context, path string) repository {
	dir, name := filepath.Split(path)
	git := func(args ...string) (string, int) {
		// Don't run a file monitor configured by the repository.
		cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir, "-c", "core.fsmonitor=false"}, args...)...)
		// A hook can export the location of another repository. Ask about this folder.
		cmd.Env = slices.DeleteFunc(os.Environ(), func(v string) bool {
			name, _, _ := strings.Cut(v, "=")
			return slices.Contains([]string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_COMMON_DIR"}, name)
		})
		out, err := cmd.Output()
		if err == nil {
			return strings.TrimRight(string(out), "\r\n"), 0
		}
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return "", exit.ExitCode()
		}
		return "", -1
	}
	root, code := git("rev-parse", "--show-toplevel")
	if code != 0 || root == "" {
		// Git may be missing or refuse this folder's owner. Say so rather than
		// letting someone assume the file is safe.
		for parent := filepath.Clean(dir); ; parent = filepath.Dir(parent) {
			if exists(filepath.Join(parent, ".git")) {
				return repository{unknown: true}
			}
			if parent == filepath.Dir(parent) {
				return repository{}
			}
		}
	}
	r := repository{root: filepath.FromSlash(root), found: true}
	_, code = git("ls-files", "--error-unmatch", "--", "./"+name)
	r.tracked = code == 0
	_, code = git("check-ignore", "-q", "--", "./"+name)
	r.ignored = code == 0
	return r
}

// planIgnore uses the closest .gitignore, or starts one at the root.
func planIgnore(root, path string) (*change, error) {
	// Git reports the real path. On macOS a temporary folder is a symlink.
	dir, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	if root, err = filepath.EvalSymlinks(root); err != nil {
		return nil, err
	}
	path = filepath.Join(dir, filepath.Base(path))
	home := root
	for parent := dir; parent != root && parent != filepath.Dir(parent); parent = filepath.Dir(parent) {
		if exists(filepath.Join(parent, ".gitignore")) {
			home = parent
			break
		}
	}
	rel, err := filepath.Rel(home, path)
	if err != nil || !filepath.IsLocal(rel) {
		return nil, invalid("%s is outside its Git repository", path)
	}
	ignore := filepath.Join(home, ".gitignore")
	before, mode, existed, err := inspectFile(ignore)
	if err != nil {
		return nil, err
	}
	if !existed {
		mode = 0644
	}
	after := appendLine(before, "/"+filepath.ToSlash(rel))
	return &change{entry: entry{Path: ignore}, before: before, after: after, mode: mode, existed: existed}, nil
}
