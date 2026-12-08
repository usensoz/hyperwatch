package collectors

import (
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

var loadLibraryEx = kernel32.NewProc("LoadLibraryExW")

func nativeShares(toolDir string) (uint64, error) {
	paths := []string{filepath.Join(toolDir, "vmGuestLib.dll")}
	if root := os.Getenv("SystemRoot"); filepath.IsAbs(root) {
		paths = append(paths, filepath.Join(root, "System32", "vmGuestLib.dll"))
	}
	for _, path := range paths {
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			if value, err := windowsShares(path); err != errSharesUnsupported {
				return value, err
			}
		}
	}
	return 0, errSharesUnsupported
}

func windowsShares(path string) (uint64, error) {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0, errSharesUnsupported
	}
	// Search for the SDK's dependencies in its installation and System32.
	const flags = 0x100 | 0x800
	handle, _, _ := loadLibraryEx.Call(uintptr(unsafe.Pointer(name)), 0, flags)
	if handle == 0 {
		return 0, errSharesUnsupported
	}
	dll := &syscall.DLL{Name: path, Handle: syscall.Handle(handle)}
	defer dll.Release()
	open, openErr := dll.FindProc("VMGuestLib_OpenHandle")
	update, updateErr := dll.FindProc("VMGuestLib_UpdateInfo")
	closeHandle, closeErr := dll.FindProc("VMGuestLib_CloseHandle")
	if openErr != nil || updateErr != nil || closeErr != nil {
		return 0, errSharesUnsupported
	}
	read64, _ := dll.FindProc("VMGuestLib_GetMemShares64")
	read32, _ := dll.FindProc("VMGuestLib_GetMemShares")
	if read64 == nil && read32 == nil {
		return 0, errSharesUnsupported
	}
	var guest uintptr
	if result, _, _ := open.Call(uintptr(unsafe.Pointer(&guest))); result != 0 {
		return 0, errSharesRead
	}
	defer closeHandle.Call(guest)
	if result, _, _ := update.Call(guest); result != 0 {
		return 0, errSharesRead
	}
	if read64 != nil {
		var value uint64
		if result, _, _ := read64.Call(guest, uintptr(unsafe.Pointer(&value))); result == 0 {
			return value, nil
		}
	}
	if read32 != nil {
		var value uint32
		if result, _, _ := read32.Call(guest, uintptr(unsafe.Pointer(&value))); result == 0 {
			return uint64(value), nil
		}
	}
	return 0, errSharesRead
}
