package monitor

import (
	"context"
	"testing"
	"time"

	"github.com/usensoz/hyperwatch/internal/analysis"
	h "github.com/usensoz/hyperwatch/internal/hypervisor"
)

func TestRecoveryRequiresHealthyObservation(t *testing.T) {
	var tracker Tracker
	for index, severity := range []analysis.Severity{analysis.Critical, analysis.Unknown, analysis.Healthy} {
		event := tracker.Observe(h.Sample{}, analysis.Assessment{Severity: severity})
		if event == nil || event.Recovery != (index == 2) {
			t.Fatalf("%s transition: %+v", severity, event)
		}
	}
}

type cancellationCollector struct {
	cancel context.CancelFunc
}

func (c cancellationCollector) Collect(context.Context) h.Sample {
	c.cancel()
	return h.Sample{}
}

func TestCanceledSampleIsNotRecorded(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	err := Run(ctx, cancellationCollector{cancel}, analysis.Thresholds{}, time.Second, func(h.Sample, analysis.Assessment) error {
		t.Error("canceled sample emitted")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
