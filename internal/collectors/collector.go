// Package collectors samples local guest memory and the VMware guest interface.
package collectors

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"time"

	"github.com/usensoz/hyperwatch/internal/detection"
	h "github.com/usensoz/hyperwatch/internal/hypervisor"
	"github.com/usensoz/hyperwatch/internal/probe"
)

const mib = 1024 * 1024

type GuestReader func() (configured, total, available h.Metric)

type Collector struct {
	Detected h.Detection
	Guest    GuestReader
	VMware   VMware
}

func New(timeout time.Duration, toolbox string) Collector {
	c := Collector{
		Detected: detection.Detect(),
		Guest:    guestMemory,
		VMware:   VMware{Runner: probe.Command{Timeout: timeout}},
	}
	if c.Detected.Kind.IsVMware() {
		c.VMware.SharesHelper = selfExecutable()
		c.VMware.Path = toolbox
		if toolbox == "" {
			name, locations := vmwareLocations(false)
			c.VMware.Path = locate(name, locations)
		}
		if c.Detected.Kind == h.VMware {
			name, locations := vmwareLocations(true)
			c.VMware.Checker = locate(name, locations)
			if c.VMware.Checker == "" && runtime.GOOS == "windows" {
				c.VMware.Checker = locate("VMwareCheckVM.exe", locations)
			}
		}
	}
	return c
}

func (c *Collector) Collect(ctx context.Context) h.Sample {
	now := time.Now()
	zone, _ := now.Zone()
	configured, total, available := c.Guest()
	metrics := map[string]h.Metric{
		h.Configured: configured, h.GuestTotal: total, h.Available: available,
	}
	diagnostics := c.VMware.Collect(ctx, &c.Detected, metrics)
	return h.Sample{
		Time: now, Zone: zone, OS: operatingSystem(),
		Hypervisor: c.Detected, Metrics: metrics, Diagnostics: diagnostics,
	}
}

func locate(name string, locations []string) string {
	for _, dir := range locations {
		if !filepath.IsAbs(dir) {
			continue
		}
		path := filepath.Join(dir, name)
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() &&
			(runtime.GOOS == "windows" || info.Mode().Perm()&0111 != 0) {
			return path
		}
	}
	if path, err := exec.LookPath(name); err == nil && filepath.IsAbs(path) {
		return path
	}
	return ""
}

// SafeRaw retains only vetted tool replies. Arbitrary stderr can include arbitrary
// host identifiers and is hidden in default reports.
func SafeRaw(command, output string) string {
	switch command {
	case "vmware-checkvm -p":
		switch output {
		case "ESX Server", "Workstation", "Unknown":
			return output
		}
	case "VMware Tools stat memres", "VMware Tools stat memlimit", "VMware Tools stat balloon", "VMware Tools stat swap":
		if safeMemoryOutput.MatchString(output) {
			return output
		}
	case "VMware Tools stat memshares", "VMware Guest SDK memory shares":
		if safeSharesOutput.MatchString(output) {
			return output
		}
	}
	if output == "" || output == "[redacted unstructured output]" {
		return output
	}
	return "[redacted unstructured output]"
}

var (
	safeMemoryOutput = regexp.MustCompile(`(?i)^(?:[0-9]{1,10}[ \t]*m(?:i)?b|unlimited|-1[ \t]*m(?:i)?b)$`)
	safeSharesOutput = regexp.MustCompile(`(?i)^[0-9]{1,20}(?:[ \t]+shares)?$`)
)

func validateGuest(configured, total, available h.Metric) (h.Metric, h.Metric, h.Metric) {
	if total.Value != nil {
		if configured.Value != nil && *configured.Value < *total.Value {
			configured = h.Missing(h.Unavailable, "bytes", "firmware total is below guest-visible memory")
		}
		if available.Value != nil && *available.Value > *total.Value {
			available = h.Missing(h.Unavailable, "bytes", "guest available memory exceeds the guest-visible total")
		}
	}
	return configured, total, available
}
