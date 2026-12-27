//go:build windows

package cli

import (
	"golang.org/x/sys/windows"
	"os"
	"unsafe"
)

var kernel32 = windows.NewLazySystemDLL("kernel32.dll")
var user32 = windows.NewLazySystemDLL("user32.dll")
var getConsoleProcessList = kernel32.NewProc("GetConsoleProcessList")
var getConsoleWindow = kernel32.NewProc("GetConsoleWindow")
var getForegroundWindow = user32.NewProc("GetForegroundWindow")

func foregroundTerminal() bool {
	if getConsoleProcessList.Find() != nil || getConsoleWindow.Find() != nil || getForegroundWindow.Find() != nil {
		return false
	}
	var pid uint32
	n, _, _ := getConsoleProcessList.Call(uintptr(unsafe.Pointer(&pid)), 1)
	if n != 1 || pid != uint32(os.Getpid()) {
		return false
	}
	con, _, _ := getConsoleWindow.Call()
	if con == 0 {
		return false
	}
	fg, _, _ := getForegroundWindow.Call()
	return fg != 0 && fg == con
}
