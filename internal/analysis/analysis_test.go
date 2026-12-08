package analysis_test

import (
	"testing"

	"github.com/usensoz/hyperwatch/internal/analysis"
	"github.com/usensoz/hyperwatch/internal/config"
	h "github.com/usensoz/hyperwatch/internal/hypervisor"
)

func TestClassification(t *testing.T) {
	const m = 1 << 20
	for _, tc := range []struct {
		label  string
		kind   h.Kind
		values map[string]uint64
		want   analysis.Severity
	}{
		{"reservation alone", h.ESXi, map[string]uint64{h.Reservation: 0}, analysis.Warning},
		{"unobserved VMware metrics", h.ESXi, map[string]uint64{h.GuestTotal: 100 * m, h.Available: 90 * m}, analysis.Unknown},
		{"unobserved Hyper-V metrics", h.HyperV, map[string]uint64{h.GuestTotal: 100 * m, h.Available: 90 * m}, analysis.Unknown},
		{"bare metal healthy", h.BareMetal, map[string]uint64{h.GuestTotal: 100 * m, h.Available: 90 * m}, analysis.Healthy},
		{"guest warning", h.KVM, map[string]uint64{h.GuestTotal: 100 * m, h.Available: 15 * m}, analysis.Warning},
		{"guest critical", h.VirtualBox, map[string]uint64{h.GuestTotal: 100 * m, h.Available: 5 * m}, analysis.Critical},
		{"balloon warning inclusive", h.ESXi, map[string]uint64{h.GuestTotal: 100 * m, h.Balloon: 10 * m}, analysis.Warning},
		{"balloon critical inclusive", h.ESXi, map[string]uint64{h.Configured: 100 * m, h.Balloon: 30 * m}, analysis.Critical},
		{"swap independently critical", h.ESXi, map[string]uint64{h.Swap: 512 * m}, analysis.Critical},
		{"limited capacity", h.ESXi, map[string]uint64{h.Configured: 100 * m, h.Limit: 80 * m}, analysis.Warning},
	} {
		t.Run(tc.label, func(t *testing.T) {
			metrics := map[string]h.Metric{}
			for key, value := range tc.values {
				metrics[key] = h.Reading(value, "bytes", "test")
			}
			result := analysis.Evaluate(h.Sample{Hypervisor: h.Detection{Kind: tc.kind}, Metrics: metrics},
				config.Defaults().Thresholds)
			if result.Severity != tc.want {
				t.Fatalf("expected %s, got %+v", tc.want, result)
			}
			if tc.label == "reservation alone" && result.PossibleCause != "" {
				t.Fatal("zero reservation inferred a host-side root cause")
			}
			if tc.label == "balloon warning inclusive" && result.RatioBasis != h.GuestTotal {
				t.Fatal("missing fallback denominator")
			}
		})
	}
}
