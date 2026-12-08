//go:build cgo && vmware_guestlib

package collectors

/*
#cgo LDFLAGS: -ldl
#include <dlfcn.h>
#include <stdint.h>
#include <stdlib.h>

static int memory_shares(const char *path, uint64_t *value) {
	void *dll = dlopen(path, RTLD_NOW | RTLD_LOCAL);
	if (!dll) {
		return 1;
	}
	int (*open_handle)(void **) = dlsym(dll, "VMGuestLib_OpenHandle");
	int (*update)(void *) = dlsym(dll, "VMGuestLib_UpdateInfo");
	int (*close_handle)(void *) = dlsym(dll, "VMGuestLib_CloseHandle");
	int (*read64)(void *, uint64_t *) = dlsym(dll, "VMGuestLib_GetMemShares64");
	int (*read32)(void *, uint32_t *) = dlsym(dll, "VMGuestLib_GetMemShares");
	int status = 1;
	if (open_handle && update && close_handle && (read64 || read32)) {
		void *guest = NULL;
		status = 2;
		if (open_handle(&guest) == 0) {
			if (update(guest) == 0) {
				uint32_t shares32 = 0;
				if (read64 && read64(guest, value) == 0) {
					status = 0;
				} else if (read32 && read32(guest, &shares32) == 0) {
					*value = shares32;
					status = 0;
				}
			}
			close_handle(guest);
		}
	}
	dlclose(dll);
	return status;
}
*/
import "C"

import (
	"path/filepath"
	"runtime"
	"unsafe"
)

func nativeShares(toolDir string) (uint64, error) {
	tuple := map[string]string{"386": "i386-linux-gnu", "amd64": "x86_64-linux-gnu", "arm64": "aarch64-linux-gnu"}[runtime.GOARCH]
	dirs := []string{filepath.Join(toolDir, "../lib"), "/usr/lib64", "/usr/lib"}
	if tuple != "" {
		dirs = append(dirs, filepath.Join("/usr/lib", tuple))
	}
	for _, dir := range dirs {
		for _, library := range []string{"libvmGuestLib.so.0", "libvmGuestLib.so"} {
			path := C.CString(filepath.Join(dir, library))
			var value C.uint64_t
			status := C.memory_shares(path, &value)
			C.free(unsafe.Pointer(path))
			switch status {
			case 0:
				return uint64(value), nil
			case 2:
				return 0, errSharesRead
			}
		}
	}
	return 0, errSharesUnsupported
}
