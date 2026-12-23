package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// shellEntries describes the profile lines that put the CLI on PATH for every
// new terminal. It returns none when PATH already works or when any profile the
// shell needs can't be edited safely, such as a symlink into a dotfiles
// repository, a read-only file or an edited copy of our lines. A partial edit
// would only work in some terminals.
// pending reports lines from an earlier setup that this terminal hasn't loaded.
func shellEntries(home string) (items []entry, pending bool) {
	target, err := nativePath()
	if err != nil || slices.Contains(filepath.SplitList(os.Getenv("PATH")), filepath.Dir(target)) {
		return nil, false
	}
	for _, profile := range shellProfiles(home) {
		b, _, _, err := inspectFile(profile)
		if err != nil {
			return nil, false
		}
		if bytes.Contains(b, []byte(shellBlock(profile))) {
			pending = true
			continue
		}
		if bytes.Contains(b, []byte(shellMarker)) || !canReplace(profile) {
			return nil, false
		}
		items = append(items, entry{Client: "shell", Kind: "path", Path: profile, Scope: "user"})
	}
	return items, pending && len(items) == 0
}

func shellProfiles(home string) []string {
	if runtime.GOOS == "windows" {
		return nil
	}
	dir := func(env, fallback string) string {
		if value := os.Getenv(env); filepath.IsAbs(value) {
			return filepath.Clean(value)
		}
		return fallback
	}
	switch filepath.Base(os.Getenv("SHELL")) {
	case "zsh":
		return []string{filepath.Join(dir("ZDOTDIR", home), ".zshrc")}
	case "fish":
		return []string{filepath.Join(dir("XDG_CONFIG_HOME", filepath.Join(home, ".config")), "fish", "config.fish")}
	case "bash":
		// Login shells, such as SSH and macOS terminals, read only the first of
		// these that exists. Other interactive shells read only .bashrc.
		login := ".bash_profile"
		for _, name := range []string{".bash_profile", ".bash_login", ".profile"} {
			if _, err := os.Lstat(filepath.Join(home, name)); err == nil {
				login = name
				break
			}
		}
		return []string{filepath.Join(home, ".bashrc"), filepath.Join(home, login)}
	}
	return nil
}

const shellMarker = "# context-dev:"

func shellLine(profile string) string {
	if strings.HasSuffix(profile, ".fish") {
		return `set -gx PATH "$HOME/.local/bin" $PATH`
	}
	return `export PATH="$HOME/.local/bin:$PATH"`
}

func shellBlock(profile string) string {
	return shellMarker + "start\n" + shellLine(profile) + "\n" + shellMarker + "end\n"
}
