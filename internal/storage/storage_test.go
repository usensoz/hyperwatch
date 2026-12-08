package storage

import (
	"os"
	"testing"
	"time"

	"github.com/usensoz/hyperwatch/internal/analysis"
	h "github.com/usensoz/hyperwatch/internal/hypervisor"
	"github.com/usensoz/hyperwatch/internal/monitor"
)

func TestRotationLockAndHistory(t *testing.T) {
	for _, format := range []string{"json", "csv"} {
		t.Run(format, func(t *testing.T) {
			store := Store{Dir: t.TempDir(), Format: format, RotateBytes: 1024, Keep: 2}
			writer, err := store.Writer()
			if err != nil {
				t.Fatal(err)
			}
			defer writer.Close()
			if second, err := store.Writer(); err == nil {
				second.Close()
				t.Fatal("second writer acquired lock")
			}
			start := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
			for index := 0; index < 80; index++ {
				amount := uint64(index)
				entry := Entry{Time: start.Add(time.Duration(index) * time.Minute),
					Hypervisor: h.ESXi, Severity: analysis.Healthy, Balloon: &amount}
				if index == 79 {
					entry.Transition = &monitor.Transition{Previous: analysis.Critical, Current: analysis.Healthy, Recovery: true}
				}
				if err := writer.Append(entry); err != nil {
					t.Fatal(err)
				}
			}
			var count uint64
			var last Entry
			if err := store.Read(func(entry Entry) error {
				if !last.Time.IsZero() && !entry.Time.After(last.Time) {
					t.Fatal("history is not in chronological order")
				}
				count++
				last = entry
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			if count == 0 || count >= 80 || last.Balloon == nil || *last.Balloon != 79 ||
				last.Transition == nil || !last.Transition.Recovery || last.Swap != nil {
				t.Fatalf("history: %d retained, last %+v", count, last)
			}
			if _, err := os.Stat(segment(store.basePath(), 3)); !os.IsNotExist(err) {
				t.Fatalf("rotation exceeded retention: %v", err)
			}
		})
	}
}

func TestWriterRepairsPartialTail(t *testing.T) {
	store := Store{Dir: t.TempDir(), Format: "json", RotateBytes: 1024, Keep: 1}
	if err := os.WriteFile(store.basePath(), []byte("{\"part"), 0600); err != nil {
		t.Fatal(err)
	}
	writer, err := store.Writer()
	if err != nil {
		t.Fatal(err)
	}
	if err := writer.Append(Entry{Time: time.Now(), Severity: analysis.Unknown}); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	count := 0
	if err := store.Read(func(Entry) error { count++; return nil }); err != nil || count != 1 {
		t.Fatalf("read %d entries: %v", count, err)
	}
}
