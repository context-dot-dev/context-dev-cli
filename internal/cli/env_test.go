package cli

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
)

const testKey = "ctxt_secret_0123456789abcdef"

func gitRepo(t *testing.T) string {
	t.Helper()
	isolate(t)
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	git(t, dir, "init", "-q")
	t.Chdir(dir)
	return dir
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
	return string(out)
}

func keyApp(t *testing.T, status int) (*application, *atomic.Int32) {
	var calls atomic.Int32
	return testApp(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/v1/org/usage" || r.Header.Get("Authorization") != "Bearer "+testKey {
			t.Errorf("unexpected check %s", r.URL)
		}
		w.WriteHeader(status)
		fmt.Fprint(w, `{"credits_remaining":1}`)
	}), &calls
}

func TestEnvSavesAnIgnoredKey(t *testing.T) {
	dir := gitRepo(t)
	t.Setenv(keyVariable, testKey)
	a, calls := keyApp(t, 200)
	out, _ := invoke(t, a, 0, "env", "--dry-run", "--json")
	if decode(t, out)["present"] != false || exists(filepath.Join(dir, ".env")) || calls.Load() != 0 {
		t.Fatal("preview had side effects", out)
	}
	out, err := invoke(t, a, 0, "env", "--json")
	d := decode(t, out)
	if d["saved"] != true || d["verified"] != true || d["source"] != "environment" || strings.Contains(out+err, testKey) {
		t.Fatal(out, err)
	}
	if textFile(t, ".env") != keyVariable+"="+testKey+"\n" || textFile(t, ".gitignore") != "/.env\n" {
		t.Fatal(textFile(t, ".gitignore"))
	}
	if info, e := os.Stat(".env"); e != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
		t.Fatal("key file is readable by others")
	}
	if status := git(t, dir, "status", "--porcelain", "-uall"); strings.Contains(status, ".env") {
		t.Fatal(status)
	}
	// A second run is a safe way to check for a key.
	out, _ = invoke(t, a, 0, "env", "--json")
	if d = decode(t, out); d["saved"] != false || d["present"] != true || calls.Load() != 1 || textFile(t, ".gitignore") != "/.env\n" {
		t.Fatal(out)
	}
}

func TestEnvKeepsTheRestOfTheFile(t *testing.T) {
	gitRepo(t)
	a, _ := keyApp(t, 403) // A restricted key is still a valid key.
	writeTestFile(t, ".gitignore", ".env*\n")
	for _, tc := range []struct {
		name, before, after string
		overwrite           bool
	}{
		{"append", "A=1\nB=2", "A=1\nB=2\nKEY\n", false},
		{"windows", "A=1\r\nB=2\r\n", "A=1\r\nB=2\r\nKEY\r\n", false},
		{"fill", "A=1\n" + keyVariable + "=\nB=2\n", "A=1\nKEY\nB=2\n", false},
		{"quoted empty", keyVariable + " = \"\"\r\nB=2\r\n", "KEY\r\nB=2\r\n", false},
		{"quoted empty with a comment", keyVariable + "=\"\" # fill this in\nB=2\n", "KEY\nB=2\n", false},
		{"blank in quotes", keyVariable + "=' '\n", "KEY\n", false},
		{"only a comment", keyVariable + "= # fill this in\n", "KEY\n", false},
		{"comment", "# " + keyVariable + "=old\n", "# " + keyVariable + "=old\nKEY\n", false},
		{"similar", "MY_" + keyVariable + "=x\n", "MY_" + keyVariable + "=x\nKEY\n", false},
		{"inside a quoted value", "NOTES=\"first\n" + keyVariable + "=placeholder\nlast\"\nB=2\n", "NOTES=\"first\n" + keyVariable + "=placeholder\nlast\"\nB=2\nKEY\n", false},
		{"after a quoted value", "NOTES='it\\'s\n" + keyVariable + "=x' # note\n" + keyVariable + "=\nB=2\n", "NOTES='it\\'s\n" + keyVariable + "=x' # note\nKEY\nB=2\n", false},
		{"unclosed quote", "NAME=\"O\n" + keyVariable + "=\nB=2\n", "NAME=\"O\nKEY\nB=2\n", false},
		{"apostrophe in a comment", "# don't\nA=it's\n" + keyVariable + "=''\n", "# don't\nA=it's\nKEY\n", false},
		{"replace multiline", keyVariable + "=\"old\nvalue\"\nB=2\n", "KEY\nB=2\n", true},
		{"replace", "export " + keyVariable + "=old_value\nB=$1\n", "export KEY\nB=$1\n", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writeTestFile(t, ".env", tc.before)
			args := []string{"env", "--stdin"}
			if tc.overwrite {
				a.in = strings.NewReader(testKey)
				invoke(t, a, 0, args...)
				if textFile(t, ".env") != tc.before {
					t.Fatal("replaced a key without --overwrite")
				}
				args = append(args, "--overwrite")
			}
			a.in = strings.NewReader(testKey + "\n")
			invoke(t, a, 0, args...)
			if got := textFile(t, ".env"); got != strings.ReplaceAll(tc.after, "KEY\n", keyVariable+"="+testKey+"\n") && got != strings.ReplaceAll(tc.after, "KEY\r\n", keyVariable+"="+testKey+"\r\n") {
				t.Fatalf("%q", got)
			}
		})
	}
}

func TestEnvMakesTheFilePrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows files use access lists")
	}
	gitRepo(t)
	t.Setenv(keyVariable, testKey)
	a, _ := keyApp(t, 200)
	saved := keyVariable + "=" + testKey + "\n"
	for _, tc := range []struct{ before, args string }{
		{"A=1\n", "env"}, {saved, "env --overwrite"}, {saved, "env"},
	} {
		writeTestFile(t, ".env", tc.before)
		if err := os.Chmod(".env", 0644); err != nil {
			t.Fatal(err)
		}
		mode := func() os.FileMode {
			info, err := os.Stat(".env")
			if err != nil {
				t.Fatal(err)
			}
			return info.Mode().Perm()
		}
		out, _ := invoke(t, a, 0, append(strings.Fields(tc.args), "--dry-run")...)
		if mode() != 0644 || !strings.Contains(out, "readable only by you") {
			t.Fatal("preview changed or hid the permissions", out)
		}
		out, _ = invoke(t, a, 0, strings.Fields(tc.args)...)
		if mode() != 0600 || !strings.Contains(out, "Only you can read .env") {
			t.Fatal(tc.args, mode(), out)
		}
		if out, _ = invoke(t, a, 0, "env"); strings.Contains(out, "Only you") {
			t.Fatal("reported a change that didn't happen", out)
		}
	}
}

func TestEnvIgnoresAnotherRepository(t *testing.T) {
	other := gitRepo(t)
	writeTestFile(t, ".gitignore", ".env\n")
	dir := gitRepo(t)
	t.Setenv("GIT_DIR", filepath.Join(other, ".git"))
	t.Setenv("GIT_WORK_TREE", other)
	t.Setenv(keyVariable, testKey)
	a, _ := keyApp(t, 200)
	invoke(t, a, 0, "env")
	if !exists(filepath.Join(dir, ".gitignore")) || textFile(t, ".gitignore") != "/.env\n" {
		t.Fatal("trusted another repository's rules")
	}
}

func TestEnvRefusesUnsafeFiles(t *testing.T) {
	dir := gitRepo(t)
	t.Setenv(keyVariable, testKey)
	a := testApp(t, nil)
	writeTestFile(t, ".env.example", keyVariable+"=\n")
	git(t, dir, "add", ".env.example")
	_, err := invoke(t, a, 2, "env", "--file", ".env.example")
	if !strings.Contains(err, "tracked by Git") || strings.Contains(textFile(t, ".env.example"), testKey) {
		t.Fatal(err)
	}
	writeTestFile(t, "twice.env", keyVariable+"=a\n"+keyVariable+"=b\n")
	invoke(t, a, 2, "env", "--file", "twice.env")
	invoke(t, a, 2, "env", "--file", "missing/.env")
	invoke(t, a, 2, "env", "--anonymous")
	invoke(t, a, 2, "env", "--profile", "work")
	if runtime.GOOS != "windows" {
		writeTestFile(t, "real.env", "")
		if e := os.Symlink("real.env", "link.env"); e != nil {
			t.Fatal(e)
		}
		if _, err = invoke(t, a, 2, "env", "--file", "link.env"); !strings.Contains(err, "symlink") {
			t.Fatal(err)
		}
	}
	// A deeper rule wins over ours, so neither file may be left behind.
	a, _ = keyApp(t, 200)
	writeTestFile(t, "app/.gitignore", "")
	writeTestFile(t, "app/config/.gitignore", "")
	writeTestFile(t, ".git/info/exclude", "")
	writeTestFile(t, "odd [name].env", "KEEP=1\n")
	_, err = invoke(t, a, 2, "env", "--file", "odd [name].env")
	if !strings.Contains(err, "Nothing was saved") || exists(".gitignore") || textFile(t, "odd [name].env") != "KEEP=1\n" {
		t.Fatal(err)
	}
}

func TestEnvInAMonorepo(t *testing.T) {
	dir := gitRepo(t)
	t.Setenv(keyVariable, testKey)
	a, _ := keyApp(t, 200)
	writeTestFile(t, ".gitignore", "node_modules")
	writeTestFile(t, "apps/web/package.json", "{}")
	invoke(t, a, 0, "env", "--file", "apps/web/.env.local")
	if textFile(t, ".gitignore") != "node_modules\n/apps/web/.env.local\n" {
		t.Fatal(textFile(t, ".gitignore"))
	}
	writeTestFile(t, "apps/api/.gitignore", "dist\n")
	t.Chdir(filepath.Join(dir, "apps", "api"))
	invoke(t, a, 0, "env")
	if textFile(t, ".gitignore") != "dist\n/.env\n" {
		t.Fatal(textFile(t, ".gitignore"))
	}
	if status := git(t, dir, "status", "--porcelain", "-uall"); strings.Contains(status, ".env") {
		t.Fatal(status)
	}
}

func TestEnvKeySources(t *testing.T) {
	isolate(t)
	t.Chdir(t.TempDir()) // Outside Git.
	a := testApp(t, nil)
	_, err := invoke(t, a, 3, "env", "--agent")
	if f := obj(decode(t, err)["error"]); f["code"] != "API_KEY_REQUIRED" || !strings.Contains(err, keysPage) {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "short", "ctxt_secret_with space 123", "ctxt_secret_'quote'0123", testKey + "\nSECOND=1"} {
		a.in = strings.NewReader(bad)
		if out, err := invoke(t, a, 2, "env", "--stdin"); bad != "" && strings.Contains(out+err, bad) {
			t.Fatal("printed the input")
		}
	}
	a, _ = keyApp(t, 401)
	a.interactive = true
	a.readSecret = func(context.Context) (string, error) { return " " + testKey + " ", nil }
	_, err = invoke(t, a, 3, "env")
	if !strings.Contains(err, "rejected") || strings.Contains(err, testKey) || exists(".env") {
		t.Fatal(err)
	}
	a, _ = keyApp(t, 500)
	a.interactive = true
	a.readSecret = func(context.Context) (string, error) { return testKey, nil }
	out, _ := invoke(t, a, 0, "env")
	if !strings.Contains(out, "couldn't be checked") || !strings.Contains(textFile(t, ".env"), testKey) || exists(".gitignore") {
		t.Fatal(out)
	}
	// A key for another server is never sent to the public API.
	t.Setenv("CONTEXT_DEV_BASE_URL", "https://proxy.example.com/v1")
	a = testApp(t, nil)
	a.in = strings.NewReader(testKey)
	out, _ = invoke(t, a, 0, "env", "--stdin", "--file", "other.env", "--json")
	if decode(t, out)["verified"] != false {
		t.Fatal(out)
	}
}

func TestEnvWarnsWhenGitCannotAnswer(t *testing.T) {
	isolate(t)
	dir := t.TempDir()
	t.Chdir(dir)
	writeTestFile(t, ".git/HEAD", "broken")
	t.Setenv(keyVariable, testKey)
	a, _ := keyApp(t, 200)
	out, _ := invoke(t, a, 0, "env", "--json")
	if decode(t, out)["git_checked"] != false {
		t.Fatal(out)
	}
}

func TestSetupBuildSkill(t *testing.T) {
	home := isolate(t)
	a := testApp(t, nil)
	skill := filepath.Join(home, ".claude", "skills", "context-build", "SKILL.md")
	out, _ := invoke(t, a, 0, "setup", "build", "--client", "claude-code,codex,goose,agy", "--yes")
	if !strings.Contains(textFile(t, skill), "name: context-build") || !strings.Contains(out, "context-dev env") ||
		exists(filepath.Join(home, ".claude", "CLAUDE.md")) || exists(filepath.Join(home, ".claude", "skills", "context-web")) {
		t.Fatal("installed more or less than the build skill", out)
	}
	for _, path := range []string{".agents/skills", ".gemini/config/skills"} {
		if !exists(filepath.Join(home, path, "context-build", "SKILL.md")) {
			t.Error("missing", path)
		}
	}
	invoke(t, a, 0, "setup", "--client", "claude-code", "--yes")
	if !strings.Contains(textFile(t, filepath.Join(home, ".claude", "skills", "context-web", "SKILL.md")), "name: context-web") {
		t.Fatal("wrong web skill")
	}
	out, _ = invoke(t, a, 0, "setup", "status", "--json")
	if strings.Contains(out, `"changed"`) {
		t.Fatal(out)
	}
	m, err := readState()
	if err != nil {
		t.Fatal(err)
	}
	for k, e := range m {
		if e.Path == skill {
			writeTestFile(t, skill, "older")
			e.Hash = digest([]byte("older"))
			m[k] = e
		}
	}
	if err = applyChanges(nil, m); err != nil {
		t.Fatal(err)
	}
	invoke(t, a, 0, "setup", "refresh", "--yes")
	if !strings.Contains(textFile(t, skill), "name: context-build") {
		t.Fatal("refresh installed the wrong skill")
	}
	writeTestFile(t, skill, "edited by hand")
	if _, stderr := invoke(t, a, 1, "setup", "build", "--client", "claude-code", "--yes"); !strings.Contains(stderr, "setup build --client claude-code") {
		t.Fatal(stderr)
	}
	writeTestFile(t, skill, string(mustSkill(skill)))
	invoke(t, a, 0, "setup", "undo", "--yes")
	if exists(skill) {
		t.Fatal("undo left the skill")
	}
}

func mustSkill(path string) []byte { content, _ := skillContent(path); return content }
