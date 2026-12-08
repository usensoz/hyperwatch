package collectors

import (
	"bufio"
	"encoding/binary"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"

	h "github.com/usensoz/hyperwatch/internal/hypervisor"
)

func guestMemory() (h.Metric, h.Metric, h.Metric) {
	configured := h.Missing(h.Unavailable, "bytes", "firmware memory device sizes unavailable")
	if table, err := os.Open("/sys/firmware/dmi/tables/DMI"); err == nil {
		defer table.Close()
		const maxTable = 1 << 20
		if data, err := io.ReadAll(io.LimitReader(table, maxTable+1)); err == nil && len(data) <= maxTable {
			if size, ok := dmiMemory(data); ok {
				configured = h.Reading(size, "bytes", "SMBIOS type 17")
			}
		}
	}

	total := h.Missing(h.Unavailable, "bytes", "MemTotal unavailable in /proc/meminfo")
	available := h.Missing(h.Unavailable, "bytes", "MemAvailable unavailable in /proc/meminfo")
	if f, err := os.Open("/proc/meminfo"); err == nil {
		defer f.Close()
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			fields := strings.Fields(scanner.Text())
			if len(fields) != 3 || fields[2] != "kB" {
				continue
			}
			if fields[0] != "MemTotal:" && fields[0] != "MemAvailable:" {
				continue
			}
			size, err := strconv.ParseUint(fields[1], 10, 54)
			if err != nil {
				continue
			}
			value := h.Reading(size*1024, "bytes", "/proc/meminfo "+strings.TrimSuffix(fields[0], ":"))
			if fields[0] == "MemTotal:" && size > 0 {
				total = value
			}
			if fields[0] == "MemAvailable:" {
				available = value
			}
		}
	}
	return validateGuest(configured, total, available)
}

// dmiMemory sums populated SMBIOS type 17 device sizes. A partially known
// inventory cannot establish a total, so unknown devices invalidate the sum.
func dmiMemory(data []byte) (uint64, bool) {
	var total uint64
	for len(data) >= 4 {
		typ, size := data[0], int(data[1])
		if size < 4 || len(data) < size+2 {
			return 0, false
		}
		if typ == 127 {
			break
		}
		if typ == 17 {
			if size < 14 {
				return 0, false
			}
			value, ok := dmiDeviceSize(data[:size])
			if !ok || total > ^uint64(0)-value {
				return 0, false
			}
			total += value
		}
		end := size
		for end+1 < len(data) && (data[end] != 0 || data[end+1] != 0) {
			end++
		}
		if end+1 >= len(data) {
			return 0, false
		}
		data = data[end+2:]
	}
	return total, total > 0
}

func dmiDeviceSize(record []byte) (uint64, bool) {
	size := binary.LittleEndian.Uint16(record[12:14])
	switch {
	case size == 0xffff:
		return 0, false
	case size == 0x7fff:
		if len(record) < 32 {
			return 0, false
		}
		extended := binary.LittleEndian.Uint32(record[28:32]) & 0x7fffffff
		return uint64(extended) * mib, extended != 0
	case size&0x8000 != 0:
		return uint64(size&0x7fff) * 1024, true
	default:
		return uint64(size) * mib, true
	}
}

func vmwareLocations(check bool) (string, []string) {
	if check {
		return "vmware-checkvm", []string{"/usr/bin", "/usr/sbin", "/usr/lib/vmware-tools/sbin", "/usr/local/bin"}
	}
	return "vmware-toolbox-cmd", []string{"/usr/bin", "/usr/local/bin", "/usr/lib/vmware-tools/bin"}
}

func operatingSystem() string {
	base := "Linux/" + runtime.GOARCH
	data, err := os.ReadFile("/proc/sys/kernel/osrelease")
	if err != nil {
		return base
	}
	for index, ch := range data {
		if (ch < '0' || ch > '9') && ch != '.' {
			data = data[:index]
			break
		}
	}
	if len(data) == 0 {
		return base
	}
	return base + " kernel " + strings.TrimRight(string(data), ".")
}
