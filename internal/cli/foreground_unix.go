//go:build linux || darwin || freebsd || netbsd || openbsd

package cli

import (
	"golang.org/x/sys/unix"
	"os"
)

func foregroundTerminal() bool {
	p, err := unix.IoctlGetInt(int(os.Stdin.Fd()), unix.TIOCGPGRP)
	return err == nil && p == unix.Getpgrp()
}
