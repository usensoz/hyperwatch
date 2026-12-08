package tests

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/usensoz/hyperwatch/internal/analysis"
	"github.com/usensoz/hyperwatch/internal/collectors"
	"github.com/usensoz/hyperwatch/internal/config"
	h "github.com/usensoz/hyperwatch/internal/hypervisor"
	"github.com/usensoz/hyperwatch/internal/monitor"
	"github.com/usensoz/hyperwatch/internal/probe"
)

type fixtureRunner map[string]string

func (r fixtureRunner) Run(_ context.Context, _ string, args ...string) probe.Result {
	if len(args) == 2 && args[0] == "stat" {
		if output, ok := r[args[1]]; ok {
			return probe.Result{Output: output, Status: "ok"}
		}
	}
	return probe.Result{Output: "Unknown stat subcommand", Status: "tool failed"}
}

func fixture(t *testing.T, stage string) fixtureRunner {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "vmware-"+stage+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var commands fixtureRunner
	if err := json.Unmarshal(data, &commands); err != nil {
		t.Fatal(err)
	}
	return commands
}

func TestPublicIncidentAndRecovery(t *testing.T) {
	const mib = 1 << 20
	collector := collectors.Collector{
		Detected: h.Detection{Kind: h.VMware},
		Guest: func() (h.Metric, h.Metric, h.Metric) {
			// The incident supplies the configured capacity. Guest OS values
			// are synthetic to make the test independent of the runner.
			return h.Reading(20480*mib, "bytes", "case capacity"),
				h.Reading(20000*mib, "bytes", "fixture"), h.Reading(15000*mib, "bytes", "fixture")
		},
		VMware: collectors.VMware{Path: "mock-toolbox", Runner: fixture(t, "before")},
	}
	thresholds := config.Defaults().Thresholds
	var tracker monitor.Tracker
	before := collector.Collect(context.Background())
	risk := analysis.Evaluate(before, thresholds)
	tracker.Observe(before, risk)
	if before.Hypervisor.Kind != h.ESXi || risk.Severity != analysis.Critical ||
		risk.BalloonPercent == nil || *risk.BalloonPercent < 64.99 ||
		*risk.BalloonPercent > 65.01 || risk.Swapping != "active" ||
		risk.ReservedPercent == nil || *risk.ReservedPercent != 0 || risk.PossibleCause == "" {
		t.Fatalf("incident assessment: %+v", risk)
	}
	if before.Metrics[h.Shares].State != h.Unsupported {
		t.Fatalf("unsupported shares: %+v", before.Metrics[h.Shares])
	}
	collector.VMware.Runner = fixture(t, "after")
	after := collector.Collect(context.Background())
	health := analysis.Evaluate(after, thresholds)
	change := tracker.Observe(after, health)
	if after.Metrics[h.Limit].State != h.Unlimited || health.Severity != analysis.Healthy ||
		health.Swapping != "inactive" || health.ReservedPercent == nil || *health.ReservedPercent != 100 ||
		health.BalloonPercent == nil || *health.BalloonPercent != 0 {
		t.Fatalf("post-remediation assessment: %+v", health)
	}
	if change == nil || !change.Recovery || tracker.Stats.BalloonBytes.Maximum != 13311*mib {
		t.Fatalf("missing recovery or peak: %+v %+v", change, tracker.Stats)
	}
}
