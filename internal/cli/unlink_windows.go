package cli

import (
	"encoding/binary"
	"os"

	"golang.org/x/sys/windows"
)

// A running image can be locked against DeleteFile. On current Windows,
// request a POSIX unlink so that open handles remain valid until exit.
func removeExecutable(path string) error {
	if err := os.Remove(path); err == nil {
		return nil
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	handle, err := windows.CreateFile(name, windows.DELETE, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(handle)
	var flags [4]byte
	binary.LittleEndian.PutUint32(flags[:], windows.FILE_DISPOSITION_DELETE|windows.FILE_DISPOSITION_POSIX_SEMANTICS)
	return windows.SetFileInformationByHandle(handle, windows.FileDispositionInfoEx, &flags[0], uint32(len(flags)))
}
