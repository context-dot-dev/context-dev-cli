//go:build !windows

package cli

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// canReplace reports whether atomicWrite can put a new file at path. That needs
// a writable folder, or a place to create it. A read-only file is left alone.
func canReplace(path string) bool {
	if _, err := os.Lstat(path); err == nil && unix.Access(path, unix.W_OK) != nil {
		return false
	}
	dir := filepath.Dir(path)
	for !exists(dir) && dir != filepath.Dir(dir) {
		dir = filepath.Dir(dir)
	}
	info, err := os.Stat(dir)
	return err == nil && info.IsDir() && unix.Access(dir, unix.W_OK|unix.X_OK) == nil
}
