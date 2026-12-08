//go:build !linux && !windows

package collectors

import "runtime"
import h "github.com/usensoz/hyperwatch/internal/hypervisor"

func guestMemory() (h.Metric, h.Metric, h.Metric) {
	metric := h.Missing(h.Unsupported, "bytes", "guest memory collection is unsupported on this OS")
	return metric, metric, metric
}

func vmwareLocations(bool) (string, []string) { return "", nil }

func operatingSystem() string { return runtime.GOOS + "/" + runtime.GOARCH }
