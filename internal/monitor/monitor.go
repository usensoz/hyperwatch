// Package monitor schedules non-overlapping samples and tracks in-memory session statistics.
package monitor

import (
	"context"
	"time"

	"github.com/usensoz/hyperwatch/internal/analysis"
	h "github.com/usensoz/hyperwatch/internal/hypervisor"
)

type Collector interface {
	Collect(context.Context) h.Sample
}

type MemoryStats struct {
	Count   uint64  `json:"measurements"`
	Minimum float64 `json:"minimum"`
	Maximum float64 `json:"maximum"`
	Average float64 `json:"average"`
}

func (s *MemoryStats) Add(value float64) {
	s.Count++
	if s.Count == 1 || value < s.Minimum {
		s.Minimum = value
	}
	if s.Count == 1 || value > s.Maximum {
		s.Maximum = value
	}
	s.Average += (value - s.Average) / float64(s.Count)
}

type Stats struct {
	Samples             uint64      `json:"samples"`
	BalloonBytes        MemoryStats `json:"balloon_bytes"`
	SwapBytes           MemoryStats `json:"hypervisor_swap_bytes"`
	GuestAvailableBytes MemoryStats `json:"guest_available_bytes"`
	GuestUtilization    MemoryStats `json:"guest_utilization_percent"`
}

func (s *Stats) Observe(balloon, swap, available *uint64, utilization *float64) {
	s.Samples++
	if balloon != nil {
		s.BalloonBytes.Add(float64(*balloon))
	}
	if swap != nil {
		s.SwapBytes.Add(float64(*swap))
	}
	if available != nil {
		s.GuestAvailableBytes.Add(float64(*available))
	}
	if utilization != nil {
		s.GuestUtilization.Add(*utilization)
	}
}

type Transition struct {
	Previous analysis.Severity `json:"previous"`
	Current  analysis.Severity `json:"current"`
	Recovery bool              `json:"recovery"`
}

type Tracker struct {
	Stats    Stats
	previous analysis.Severity
	impaired bool
}

func (t *Tracker) Observe(sample h.Sample, assessment analysis.Assessment) *Transition {
	t.Stats.Observe(sample.Metrics[h.Balloon].Value, sample.Metrics[h.Swap].Value,
		sample.Metrics[h.Available].Value, assessment.GuestUtilization)

	previous, current := t.previous, assessment.Severity
	t.previous = current
	recovered := current == analysis.Healthy && t.impaired
	if current == analysis.Warning || current == analysis.Critical {
		t.impaired = true
	} else if recovered {
		t.impaired = false
	}
	if (previous == "" && !t.impaired) || previous == current {
		return nil
	}
	if previous == "" {
		previous = analysis.Unknown
	}
	return &Transition{Previous: previous, Current: current, Recovery: recovered}
}

func Run(ctx context.Context, collector Collector, thresholds analysis.Thresholds, interval time.Duration, receive func(h.Sample, analysis.Assessment) error) error {
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-timer.C:
			if ctx.Err() != nil {
				return nil
			}
			started := time.Now()
			sample := collector.Collect(ctx)
			if ctx.Err() != nil {
				return nil
			}
			if err := receive(sample, analysis.Evaluate(sample, thresholds)); err != nil {
				return err
			}
			delay := interval - time.Since(started)
			if delay < interval/10 {
				delay = interval / 10
			}
			timer.Reset(delay)
		}
	}
}
