package main

import (
	"syscall"
	"unsafe"
)

// Titre de la fenêtre noire (console Windows)
func setConsoleTitle(t string) {
	p, err := syscall.UTF16PtrFromString(t)
	if err != nil {
		return
	}
	syscall.NewLazyDLL("kernel32.dll").NewProc("SetConsoleTitleW").Call(uintptr(unsafe.Pointer(p)))
}
