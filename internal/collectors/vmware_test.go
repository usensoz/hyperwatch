package collectors

import (
	"context"
	"strings"
	"testing"

	h "github.com/usensoz/hyperwatch/internal/hypervisor"
	"github.com/usensoz/hyperwatch/internal/probe"
)

func TestParseStat(t *testing.T) {
	for _, tc := range []struct {
		key, raw           string
		want               uint64
		unlimited, invalid bool
	}{
		{h.Balloon, "13311 MB", 13311 * mib, false, false},
		{h.Balloon, "0 MB", 0, false, false},
		{h.Limit, "20480 MiB", 20480 * mib, false, false},
		{h.Limit, "4294967295 MB", 0, true, false},
		{h.Limit, "Unlimited", 0, true, false},
		{h.Limit, "-1 MB", 0, true, false},
		{h.Shares, "4294967296 shares", 4294967296, false, false},
		{h.Balloon, "4294967295 MB", 0, false, true},
		{h.Limit, "4294967296 MB", 0, false, true},
		{h.Shares, "1 MB", 0, false, true},
		{h.Swap, "error: host 192.0.2.1 has 10 MB", 0, false, true},
		{h.Swap, "5", 0, false, true},
		{h.Balloon, "-1 MB", 0, false, true},
	} {
		t.Run(tc.key+"/"+tc.raw, func(t *testing.T) {
			value, unlimited, err := parseStat(tc.key, tc.raw)
			if value != tc.want || unlimited != tc.unlimited || (err != nil) != tc.invalid {
				t.Fatalf("got (%d, %t, %v)", value, unlimited, err)
			}
		})
	}
}

type panicRunner struct{}

func (panicRunner) Run(context.Context, string, ...string) probe.Result {
	panic("unsupported hypervisors must not execute VMware Tools")
}

func TestUnsupportedVMwareMetrics(t *testing.T) {
	for _, kind := range []h.Kind{h.Workstation, h.HyperV, h.KVM, h.VirtualBox, h.BareMetal} {
		v := VMware{Path: "tool", Runner: panicRunner{}}
		detected := h.Detection{Kind: kind}
		metrics := map[string]h.Metric{}
		if raw := v.Collect(context.Background(), &detected, metrics); len(raw) != 0 {
			t.Fatalf("%s unexpectedly collected raw output", kind)
		}
		for _, stat := range vmwareStats {
			if got := metrics[stat.key]; got.State != h.Unsupported || got.Value != nil {
				t.Fatalf("%s %s: %+v", kind, stat.key, got)
			}
		}
	}
}

func TestUnavailableIsDifferentFromZero(t *testing.T) {
	for _, status := range []string{"timed out", "permission denied", "tool missing", "output too large"} {
		value := parseResult(h.Balloon, "bytes", "tool", probe.Result{Output: "0 MB", Status: status})
		if value.State != h.Unavailable || value.Value != nil || value.Reason != status {
			t.Fatalf("%s: %+v", status, value)
		}
	}
	value := parseResult(h.Balloon, "bytes", "tool",
		probe.Result{Output: "Failed to get ballooned memory: The host does not support this feature", Status: "tool failed"})
	if value.State != h.Unsupported {
		t.Fatalf("unsupported metric response: %+v", value)
	}
	if strings.Contains(SafeRaw("VMware Tools stat swap", "host db-private.internal 192.0.2.1"), "internal") {
		t.Fatal("default raw output contained identifiers")
	}
}

type sharesRunner struct{}

func (sharesRunner) Run(_ context.Context, exe string, args ...string) probe.Result {
	switch {
	case exe == "helper" && args[0] == SharesProbeArgument:
		return probe.Result{Output: "4294967296 shares", Status: "ok"}
	case args[0] == "-p":
		return probe.Result{Output: "ESX Server", Status: "ok"}
	case args[1] == "memshares":
		return probe.Result{Output: "Unknown command", Status: "tool failed"}
	default:
		return probe.Result{Output: "0 MB", Status: "ok"}
	}
}

func TestVMwareSDKFallback(t *testing.T) {
	v := VMware{Path: "tool", Checker: "checker", SharesHelper: "helper", Runner: sharesRunner{}}
	detected := h.Detection{Kind: h.VMware}
	metrics := map[string]h.Metric{}
	v.Collect(context.Background(), &detected, metrics)
	got := metrics[h.Shares]
	if detected.Kind != h.ESXi || got.Value == nil || *got.Value != 4294967296 || got.Source != "VMware Guest SDK memory shares" {
		t.Fatalf("%+v, %+v", detected, got)
	}
}
