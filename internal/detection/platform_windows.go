package detection

import (
	"syscall"
	"unsafe"
)

func platformSignals() Signals {
	s := cpuSignals()
	const path = `HARDWARE\DESCRIPTION\System\BIOS`
	keyName, _ := syscall.UTF16PtrFromString(path)
	var key syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, keyName, 0, syscall.KEY_QUERY_VALUE, &key) != nil {
		return s
	}
	defer syscall.RegCloseKey(key)
	s.Vendor = registryString(key, "SystemManufacturer")
	s.Model = registryString(key, "SystemProductName")
	s.BIOS = registryString(key, "BIOSVendor") + " " + registryString(key, "BIOSVersion")
	return s
}

func registryString(key syscall.Handle, name string) string {
	field, _ := syscall.UTF16PtrFromString(name)
	var data [256]uint16
	size := uint32(len(data) * 2)
	var kind uint32
	if syscall.RegQueryValueEx(key, field, nil, &kind, (*byte)(unsafe.Pointer(&data[0])), &size) != nil ||
		kind != syscall.REG_SZ || size%2 != 0 || size > uint32(len(data)*2) {
		return ""
	}
	return syscall.UTF16ToString(data[:size/2])
}
