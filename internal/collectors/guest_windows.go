package collectors

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"

	h "github.com/usensoz/hyperwatch/internal/hypervisor"
)

type memoryStatus struct {
	Length                   uint32
	Load                     uint32
	TotalPhysical            uint64
	AvailablePhysical        uint64
	TotalPageFile            uint64
	AvailablePageFile        uint64
	TotalVirtual             uint64
	AvailableVirtual         uint64
	AvailableExtendedVirtual uint64
}

var (
	kernel32                  = syscall.NewLazyDLL("kernel32.dll")
	globalMemoryStatusEx      = kernel32.NewProc("GlobalMemoryStatusEx")
	physicallyInstalledMemory = kernel32.NewProc("GetPhysicallyInstalledSystemMemory")
)

func guestMemory() (h.Metric, h.Metric, h.Metric) {
	configured := h.Missing(h.Unavailable, "bytes", "SMBIOS installed memory unavailable")
	total := h.Missing(h.Unavailable, "bytes", "GlobalMemoryStatusEx failed")
	available := total
	var kb uint64
	if ok, _, _ := physicallyInstalledMemory.Call(uintptr(unsafe.Pointer(&kb))); ok != 0 && kb > 0 && kb < 1<<54 {
		configured = h.Reading(kb*1024, "bytes", "Windows SMBIOS installed memory")
	}
	var status memoryStatus
	status.Length = uint32(unsafe.Sizeof(status))
	if ok, _, _ := globalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&status))); ok != 0 && status.TotalPhysical > 0 {
		total = h.Reading(status.TotalPhysical, "bytes", "Windows GlobalMemoryStatusEx")
		available = h.Reading(status.AvailablePhysical, "bytes", "Windows GlobalMemoryStatusEx")
	}
	return validateGuest(configured, total, available)
}

func vmwareLocations(check bool) (string, []string) {
	var locations []string
	for _, name := range []string{"ProgramW6432", "ProgramFiles", "ProgramFiles(x86)"} {
		if root := os.Getenv(name); filepath.IsAbs(root) {
			locations = append(locations, filepath.Join(root, "VMware", "VMware Tools"))
		}
	}
	if check {
		return "vmware-checkvm.exe", locations
	}
	return "VMwareToolboxCmd.exe", locations
}

type osVersion struct {
	Size             uint32
	Major            uint32
	Minor            uint32
	Build            uint32
	Platform         uint32
	ServicePack      [128]uint16
	ServicePackMajor uint16
	ServicePackMinor uint16
	SuiteMask        uint16
	ProductType      byte
	Reserved         byte
}

var rtlGetVersion = syscall.NewLazyDLL("ntdll.dll").NewProc("RtlGetVersion")

func operatingSystem() string {
	info := osVersion{}
	info.Size = uint32(unsafe.Sizeof(info))
	status, _, _ := rtlGetVersion.Call(uintptr(unsafe.Pointer(&info)))
	name := "Windows"
	if status != 0 {
		return name + "/" + runtime.GOARCH
	}
	if info.ProductType != 1 {
		name = "Windows Server"
		if info.Major == 6 && info.Minor == 3 {
			name += " 2012 R2"
		}
	}
	return fmt.Sprintf("%s/%s %d.%d.%d", name, runtime.GOARCH, info.Major, info.Minor, info.Build)
}
