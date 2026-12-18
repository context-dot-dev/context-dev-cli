//go:build !windows

package cli

import "os"

func removeExecutable(path string) error { return os.Remove(path) }
