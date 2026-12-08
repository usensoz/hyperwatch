package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCLIWatchAndHistory(t *testing.T) {
	directory := t.TempDir()
	var out, stderr bytes.Buffer
	args := []string{"watch", "--count", "1", "--format", "json", "--log-format", "csv", "--history-dir", directory}
	if code := run(context.Background(), args, &out, &stderr); code != 0 {
		t.Fatalf("watch exited %d: %s", code, stderr.String())
	}
	var live liveSample
	if err := json.Unmarshal(out.Bytes(), &live); err != nil || live.Session.Samples != 1 {
		t.Fatalf("invalid live JSON: %v (%s)", err, out.String())
	}
	out.Reset()
	args = []string{"history", "--format", "json", "--log-format", "csv", "--history-dir", directory}
	if code := run(context.Background(), args, &out, &stderr); code != 0 {
		t.Fatalf("history exited %d: %s", code, stderr.String())
	}
	var history historyResult
	if err := json.Unmarshal(out.Bytes(), &history); err != nil || history.Statistics.Samples != 1 || len(history.Recent) != 1 {
		t.Fatalf("invalid history JSON: %v (%s)", err, out.String())
	}
}

func TestConfigAndCLIOverrides(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(filename, []byte(`{"interval":"15s","thresholds":{"balloon_warning_percent":7}}`), 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"--config", filename, "--balloon-warning", "12"}
	opt, err := parse("watch", args, &bytes.Buffer{})
	if err != nil || opt.settings.Interval != "15s" || opt.settings.Thresholds.BalloonWarning != 12 ||
		opt.settings.Thresholds.BalloonCritical != 30 {
		t.Fatalf("config precedence: %+v %v", opt, err)
	}
}
