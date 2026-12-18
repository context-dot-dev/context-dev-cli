//go:build !windows

package cli

import "os"

func removeExecutable(path, _ string) error { return os.Remove(path) }

func replaceExecutable(path, _ string, b []byte) error { return atomicWrite(path, b, 0755) }
