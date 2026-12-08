# Configuration

Pass `--config docs/hyperwatch.example.json` to `scan`, `status`, `watch`, `report` or `history`. Defaults are applied first, configuration values second, and explicit CLI flags last. You can omit any setting. Unknown keys and invalid setting values return exit code 2.

| JSON setting | CLI flag | Default |
| --- | --- | --- |
| `interval` | `--interval` | `30s` |
| `command_timeout` | `--command-timeout` | `2s` per VMware command |
| `thresholds.balloon_warning_percent` | `--balloon-warning` | `10` |
| `thresholds.balloon_critical_percent` | `--balloon-critical` | `30` |
| `thresholds.guest_warning_percent` | `--guest-warning` | `85` |
| `thresholds.guest_critical_percent` | `--guest-critical` | `95` |
| `thresholds.swap_warning_mib` | `--swap-warning` | `1` |
| `thresholds.swap_critical_mib` | `--swap-critical` | `512` |
| `history_dir` | `--history-dir` | Per-user cache directory plus `hyperwatch` |
| `log_format` | `--log-format` | `json` |
| `rotate_bytes` | `--rotate-bytes` | `5242880` |
| `keep` | `--keep` | `5` rotated backups |
| `vmware_toolbox` | `--vmware-toolbox` | Auto-discovery |

Valid monitoring intervals are 1 second to 24 hours. Per-command timeout values range from 50 milliseconds to 1 minute. Samples do not overlap. Slow probes can lengthen the effective interval. The warning threshold must be positive and no greater than the critical threshold. Percentage thresholds cannot exceed 100%.

`watch --count 3` collects three samples and exits. Ctrl+C stops continuous monitoring. `--no-log` keeps session statistics in memory without saving history. `--format json` emits one JSON object per line to stdout. The separate `--log-format` selects the persistent format.

History normally resides at `%LocalAppData%\hyperwatch` on Windows and `${XDG_CACHE_HOME:-$HOME/.cache}/hyperwatch` on Linux. JSON Lines uses `history.jsonl`. CSV uses `history.csv`. Rotation uses numbered suffixes, where `.1` is the most recent backup. To read CSV logs, use the same directory, format and retention settings used by `watch`. `history --limit 0` displays summary statistics only. Use a dedicated directory per machine or VM if logs are copied between systems.
