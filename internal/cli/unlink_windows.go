package cli

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"golang.org/x/sys/windows"
)

func removeExecutable(path, prior string) error {
	if err := os.Remove(path); err == nil {
		return nil
	}
	return moveRunningImage(path, prior, nil)
}

func replaceExecutable(path, prior string, b []byte) error {
	err := atomicWrite(path, b, 0755)
	var rename *os.LinkError
	if prior == "" || !errors.As(err, &rename) {
		return err
	}
	return moveRunningImage(path, prior, b)
}

// Windows locks the executing image against deletion and replacement. Move
// the verified old image aside first. A failed swap restores the original.
func moveRunningImage(path, prior string, next []byte) error {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp(filepath.Dir(path), ".context-dev-old-")
	if err != nil {
		return err
	}
	old := filepath.Join(dir, "previous.exe")
	if err = os.Rename(path, old); err != nil {
		os.Remove(dir)
		return err
	}
	restore := func(cause error) error {
		if err := os.Rename(old, path); err != nil {
			return errors.Join(cause, fmt.Errorf("restore %s: %w", old, err))
		}
		os.Remove(dir)
		return cause
	}
	if sum, err := fileHash(old); err != nil || sum != prior {
		return restore(fmt.Errorf("installed binary changed during setup"))
	}
	if next != nil {
		if err = atomicWrite(path, next, 0755); err != nil {
			return restore(err)
		}
	}
	// Use a fixed system program and a literal path, never shell interpolation.
	// The helper only deletes the original bytes after our process releases them.
	const cleanup = `
$ErrorActionPreference = 'Stop'
$dir = $env:CONTEXT_CLI_OLD_DIR
$file = [IO.Path]::Combine($dir, 'previous.exe')
$sha = [Security.Cryptography.SHA256]::Create()
for ($i=0; $i -lt 100; $i++) {
  [Threading.Thread]::Sleep(150)
  try {
    if ([IO.File]::Exists($file)) {
      $sum = $sha.ComputeHash([IO.File]::ReadAllBytes($file))
      if ([BitConverter]::ToString($sum).Replace('-', '') -ne $env:CONTEXT_CLI_OLD_HASH) { exit 1 }
      [IO.File]::Delete($file)
    }
    [IO.Directory]::Delete($dir)
    exit 0
  } catch { continue }
}
exit 1`
	cmd := exec.Command(filepath.Join(system, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", cleanup)
	cmd.Dir = system
	cmd.Env = []string{"CONTEXT_CLI_OLD_DIR=" + dir, "CONTEXT_CLI_OLD_HASH=" + prior}
	if err = cmd.Start(); err != nil {
		return restore(err)
	}
	return cmd.Process.Release()
}
