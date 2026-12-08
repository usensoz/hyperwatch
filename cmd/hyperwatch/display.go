package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/usensoz/hyperwatch/internal/analysis"
	h "github.com/usensoz/hyperwatch/internal/hypervisor"
	"github.com/usensoz/hyperwatch/internal/monitor"
	"github.com/usensoz/hyperwatch/internal/report"
	"github.com/usensoz/hyperwatch/internal/storage"
)

func writeSnapshot(out io.Writer, s h.Sample, a analysis.Assessment, detailed bool) error {
	var buf bytes.Buffer
	fmt.Fprintln(&buf, "HYPERWATCH")
	fmt.Fprintf(&buf, "%s (%s) · %s\n\n", s.Time.Format(time.RFC3339), s.Zone, s.OS)
	fmt.Fprintf(&buf, "%-24s %s\n", "Hypervisor", s.Hypervisor.Kind)
	if detailed {
		fmt.Fprintf(&buf, "%-24s %s\n", "Detection", s.Hypervisor.Evidence)
	}
	for _, field := range h.Metrics {
		metric := s.Metrics[field.Key]
		fmt.Fprintf(&buf, "%-24s %s", field.Label, report.MetricValue(metric))
		if metric.Reason != "" {
			fmt.Fprintf(&buf, " (%s: %s)", metric.State, metric.Reason)
		} else if detailed && metric.Source != "" {
			fmt.Fprintf(&buf, " (%s)", metric.Source)
		}
		fmt.Fprintln(&buf)
	}
	fmt.Fprintf(&buf, "%-24s %s\n", "Ballooning Ratio", report.Percent(a.BalloonPercent))
	fmt.Fprintf(&buf, "%-24s %s\n", "Reservation Ratio", report.Percent(a.ReservedPercent))
	if a.RatioBasis != "" {
		basis := "firmware-reported configured guest RAM"
		if a.RatioBasis == h.GuestTotal {
			basis = "guest-visible RAM (estimate)"
		}
		fmt.Fprintf(&buf, "%-24s %s\n", "VMware Ratio Basis", basis)
	}
	fmt.Fprintf(&buf, "%-24s %s\n", "Guest Utilization", report.Percent(a.GuestUtilization))
	fmt.Fprintf(&buf, "%-24s %s\n", "Hypervisor Swapping", a.Swapping)
	fmt.Fprintf(&buf, "\nSTATUS: %s\n", a.Severity)
	for _, finding := range a.Findings {
		fmt.Fprintf(&buf, "  [%s] %s\n", finding.Level, finding.Text)
	}
	if detailed {
		if a.PossibleCause != "" {
			fmt.Fprintf(&buf, "\nPossible cause: %s\n", a.PossibleCause)
		}
		for _, recommendation := range a.Recommendations {
			fmt.Fprintf(&buf, "Recommendation: %s\n", recommendation)
		}
		for _, diagnostic := range s.Diagnostics {
			fmt.Fprintf(&buf, "Diagnostic: %s (%s) %s\n", diagnostic.Command, diagnostic.Result, diagnostic.Output)
		}
	}
	_, err := out.Write(buf.Bytes())
	return err
}

type liveSample struct {
	Measurement h.Sample            `json:"measurement"`
	Assessment  analysis.Assessment `json:"assessment"`
	Session     monitor.Stats       `json:"session_statistics"`
	Transition  *monitor.Transition `json:"transition,omitempty"`
}

func watch(ctx context.Context, collector monitor.Collector, interval time.Duration, store storage.Store, opts options, out io.Writer) (err error) {
	var writer *storage.Writer
	if !opts.noLog {
		writer, err = store.Writer()
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, writer.Close()) }()
	}
	var tracker monitor.Tracker
	var lastEvent string
	stop := errors.New("watch sample count reached")
	encoder := json.NewEncoder(out)
	var refresh func()
	if opts.format == "text" {
		refresh = terminalRefresh(out)
	}
	err = monitor.Run(ctx, collector, opts.settings.Thresholds, interval, func(s h.Sample, a analysis.Assessment) error {
		event := tracker.Observe(s, a)
		if writer != nil {
			if err := writer.Append(storage.Record(s, a, event)); err != nil {
				return err
			}
		}
		if opts.format == "json" {
			s.Diagnostics = nil
			if err := encoder.Encode(liveSample{s, a, tracker.Stats, event}); err != nil {
				return err
			}
		} else {
			var buf bytes.Buffer
			if refresh != nil {
				refresh()
			}
			if err := writeSnapshot(&buf, s, a, false); err != nil {
				return err
			}
			fmt.Fprintf(&buf, "\nSession samples: %d\n", tracker.Stats.Samples)
			showStats(&buf, "Ballooned memory", tracker.Stats.BalloonBytes, false)
			showStats(&buf, "Hypervisor swap", tracker.Stats.SwapBytes, false)
			showStats(&buf, "Guest available memory", tracker.Stats.GuestAvailableBytes, false)
			if event != nil {
				lastEvent = fmt.Sprintf("%s: %s → %s", s.Time.Format(time.RFC3339), event.Previous, event.Current)
				if event.Recovery {
					lastEvent += " (recovered)"
				}
			}
			if lastEvent != "" && (refresh != nil || event != nil) {
				fmt.Fprintf(&buf, "\nLast transition: %s\n", lastEvent)
			}
			fmt.Fprintln(&buf)
			if _, err := out.Write(buf.Bytes()); err != nil {
				return err
			}
		}
		if opts.count > 0 && tracker.Stats.Samples >= uint64(opts.count) {
			return stop
		}
		return nil
	})
	if errors.Is(err, stop) {
		return nil
	}
	return err
}

type historyResult struct {
	Statistics monitor.Stats   `json:"statistics"`
	Recent     []storage.Entry `json:"recent"`
}

func showHistory(out io.Writer, store storage.Store, format string, limit int) error {
	history := historyResult{Recent: []storage.Entry{}}
	recent := make([]storage.Entry, limit)
	next, used := 0, 0
	err := store.Read(func(entry storage.Entry) error {
		history.Statistics.Observe(entry.Balloon, entry.Swap, entry.Available, entry.Utilization)
		if limit > 0 {
			recent[next] = entry
			next = (next + 1) % limit
			if used < limit {
				used++
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	for index := 0; index < used; index++ {
		history.Recent = append(history.Recent, recent[(next+limit-used+index)%limit])
	}
	if format == "json" {
		return json.NewEncoder(out).Encode(history)
	}
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "Retained samples: %d\n", history.Statistics.Samples)
	showStats(&buf, "Ballooned memory", history.Statistics.BalloonBytes, false)
	showStats(&buf, "Hypervisor swap", history.Statistics.SwapBytes, false)
	showStats(&buf, "Guest available memory", history.Statistics.GuestAvailableBytes, false)
	showStats(&buf, "Guest memory utilization", history.Statistics.GuestUtilization, true)
	for _, entry := range history.Recent {
		fmt.Fprintf(&buf, "%s  %-8s  %s", entry.Time.Format(time.RFC3339), entry.Severity, entry.Hypervisor)
		if entry.Transition != nil && entry.Transition.Recovery {
			fmt.Fprint(&buf, "  (recovered)")
		}
		fmt.Fprintln(&buf)
	}
	_, err = out.Write(buf.Bytes())
	return err
}

func showStats(buf *bytes.Buffer, label string, stats monitor.MemoryStats, percent bool) {
	if stats.Count == 0 {
		fmt.Fprintf(buf, "%s: unavailable\n", label)
		return
	}
	display := func(value float64) string {
		if percent {
			return report.Percent(&value)
		}
		return report.Bytes(uint64(value))
	}
	fmt.Fprintf(buf, "%s: min %s · average %s · peak %s (%d samples)\n", label,
		display(stats.Minimum), display(stats.Average), display(stats.Maximum), stats.Count)
}
