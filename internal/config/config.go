// Package config loads the optional strict JSON configuration.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/usensoz/hyperwatch/internal/analysis"
)

type Settings struct {
	Interval       string              `json:"interval"`
	CommandTimeout string              `json:"command_timeout"`
	Thresholds     analysis.Thresholds `json:"thresholds"`
	HistoryDir     string              `json:"history_dir"`
	LogFormat      string              `json:"log_format"`
	RotateBytes    int64               `json:"rotate_bytes"`
	Keep           int                 `json:"keep"`
	Toolbox        string              `json:"vmware_toolbox"`
}

func Defaults() Settings {
	cache, _ := os.UserCacheDir()
	historyDir := ""
	if filepath.IsAbs(cache) {
		historyDir = filepath.Join(cache, "hyperwatch")
	}
	return Settings{
		Interval: "30s", CommandTimeout: "2s", HistoryDir: historyDir,
		LogFormat: "json", RotateBytes: 5 * 1024 * 1024, Keep: 5,
		Thresholds: analysis.Thresholds{
			BalloonWarning: 10, BalloonCritical: 30,
			GuestWarning: 85, GuestCritical: 95,
			SwapWarning: 1, SwapCritical: 512,
		},
	}
}

func Load(path string) (Settings, error) {
	settings := Defaults()
	if path == "" {
		return settings, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return settings, err
	}
	defer f.Close()
	const maxConfig = 32 * 1024
	data, err := io.ReadAll(io.LimitReader(f, maxConfig+1))
	if err != nil {
		return settings, err
	}
	if len(data) > maxConfig {
		return settings, errors.New("configuration exceeds 32 KiB")
	}
	data = bytes.TrimSpace(data)
	if len(data) == 0 || data[0] != '{' || !json.Valid(data) {
		return settings, errors.New("configuration must be one JSON object")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&settings); err != nil {
		return settings, fmt.Errorf("invalid configuration: %w", err)
	}
	return settings, nil
}

func (s Settings) Validate() (interval, timeout time.Duration, err error) {
	interval, err = time.ParseDuration(s.Interval)
	if err != nil || interval < time.Second || interval > 24*time.Hour {
		return 0, 0, errors.New("interval must be between 1s and 24h")
	}
	timeout, err = time.ParseDuration(s.CommandTimeout)
	if err != nil || timeout < 50*time.Millisecond || timeout > time.Minute {
		return 0, 0, errors.New("command timeout must be between 50ms and 1m")
	}
	if !s.Thresholds.Valid() {
		return 0, 0, errors.New("thresholds must be positive and ordered; percentage thresholds are capped at 100")
	}
	if s.LogFormat != "json" && s.LogFormat != "csv" {
		return 0, 0, errors.New("log format must be json or csv")
	}
	if s.RotateBytes < 1024 || s.RotateBytes > 1<<30 || s.Keep < 0 || s.Keep > 100 {
		return 0, 0, errors.New("rotation requires 1024 to 1073741824 bytes and 0 to 100 backups")
	}
	if s.Toolbox != "" && !filepath.IsAbs(s.Toolbox) {
		return 0, 0, errors.New("vmware_toolbox must be an absolute path to a trusted VMware Toolbox binary")
	}
	return interval, timeout, nil
}
