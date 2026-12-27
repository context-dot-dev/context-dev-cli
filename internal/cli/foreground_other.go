//go:build !windows && !linux && !darwin && !freebsd && !netbsd && !openbsd

package cli

// Disable automatic update checks where foreground ownership is not available.
func foregroundTerminal() bool { return false }
