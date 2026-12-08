package detection

import (
	"os"
	"strings"
)

func platformSignals() Signals {
	s := cpuSignals()
	s.Vendor = firmware("/sys/class/dmi/id/sys_vendor")
	s.Model = firmware("/sys/class/dmi/id/product_name")
	s.BIOS = firmware("/sys/class/dmi/id/bios_vendor") + " " + firmware("/sys/class/dmi/id/bios_version")
	dt := firmware("/sys/firmware/devicetree/base/hypervisor/compatible") + " " +
		firmware("/sys/firmware/devicetree/base/compatible")
	s.BIOS += " " + dt
	s.VirtualFirmware = firmware("/sys/hypervisor/type") != "" ||
		strings.Contains(strings.ToLower(s.Vendor+" "+s.Model+" "+dt), "virtual")
	return s
}

func firmware(path string) string {
	data, _ := os.ReadFile(path)
	return strings.Trim(string(data), "\x00 \t\r\n")
}
