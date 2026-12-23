package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// shellEntry describes the profile line that puts the CLI on PATH for new
// terminals. It returns nil when PATH already works or the profile isn't one
// we can edit safely, including a symlink into a dotfiles repository.
// pending reports a line from an earlier setup that this terminal hasn't loaded.
func shellEntry(home string) (item *entry, pending bool) {
	target, err := nativePath()
	if err != nil || slices.Contains(filepath.SplitList(os.Getenv("PATH")), filepath.Dir(target)) {
		return nil, false
	}
	profile := shellProfile(home)
	if profile == "" {
		return nil, false
	}
	b, _, _, err := inspectFile(profile)
	if err != nil {
		return nil, false
	}
	if bytes.Contains(b, []byte(shellMarker)) {
		return nil, true
	}
	return &entry{Client: "shell", Kind: "path", Path: profile, Scope: "user"}, false
}

func shellProfile(home string) string {
	if runtime.GOOS == "windows" {
		return ""
	}
	dir := func(env, fallback string) string {
		if value := os.Getenv(env); filepath.IsAbs(value) {
			return filepath.Clean(value)
		}
		return fallback
	}
	switch filepath.Base(os.Getenv("SHELL")) {
	case "zsh":
		return filepath.Join(dir("ZDOTDIR", home), ".zshrc")
	case "fish":
		return filepath.Join(dir("XDG_CONFIG_HOME", filepath.Join(home, ".config")), "fish", "config.fish")
	case "bash":
		if runtime.GOOS != "darwin" {
			return filepath.Join(home, ".bashrc")
		}
		// macOS terminals start login shells, which read the first of these.
		for _, name := range []string{".bash_profile", ".bash_login", ".profile"} {
			if exists(filepath.Join(home, name)) {
				return filepath.Join(home, name)
			}
		}
		return filepath.Join(home, ".bash_profile")
	}
	return ""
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
