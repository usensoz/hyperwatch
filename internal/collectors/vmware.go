package collectors

import (
	"context"
	"errors"
	"strconv"
	"strings"

	h "github.com/usensoz/hyperwatch/internal/hypervisor"
	"github.com/usensoz/hyperwatch/internal/probe"
)

type VMware struct {
	Path         string
	Checker      string
	SharesHelper string
	Runner       probe.Runner
}

var vmwareStats = []struct {
	key, name, unit string
}{
	{h.Reservation, "memres", "bytes"},
	{h.Limit, "memlimit", "bytes"},
	{h.Balloon, "balloon", "bytes"},
	{h.Swap, "swap", "bytes"},
	{h.Shares, "memshares", "shares"},
}

func (v VMware) Collect(ctx context.Context, detected *h.Detection, metrics map[string]h.Metric) []h.Diagnostic {
	var diagnostics []h.Diagnostic
	if detected.Kind == h.VMware && v.Checker != "" {
		result := v.Runner.Run(ctx, v.Checker, "-p")
		diagnostics = append(diagnostics, diagnostic("vmware-checkvm -p", result))
		if result.Status == "ok" {
			switch result.Output {
			case "ESX Server":
				*detected = h.Detection{Kind: h.ESXi, Evidence: "vmware-checkvm identifies ESX Server"}
			case "Workstation":
				*detected = h.Detection{Kind: h.Workstation, Evidence: "vmware-checkvm identifies Workstation"}
			}
		}
	}
	for _, stat := range vmwareStats {
		switch {
		case detected.Kind == h.Unknown:
			metrics[stat.key] = h.Missing(h.Unavailable, stat.unit, "VMware guest environment could not be established")
		case !detected.Kind.IsVMware() || detected.Kind == h.Workstation:
			metrics[stat.key] = h.Missing(h.Unsupported, stat.unit, "requires VMware ESXi guest statistics")
		case v.Path == "":
			metrics[stat.key] = h.Missing(h.Unavailable, stat.unit, "VMware Toolbox command was not found")
		case ctx.Err() != nil:
			metrics[stat.key] = h.Missing(h.Unavailable, stat.unit, "collection cancelled")
		default:
			command := "VMware Tools stat " + stat.name
			result := v.Runner.Run(ctx, v.Path, "stat", stat.name)
			metric := parseResult(stat.key, stat.unit, command, result)
			if stat.key == h.Shares && metric.State != h.Measured && v.SharesHelper != "" {
				diagnostics = append(diagnostics, diagnostic(command, result))
				command = "VMware Guest SDK memory shares"
				result = v.Runner.Run(ctx, v.SharesHelper, SharesProbeArgument, v.Path)
				metric = parseResult(stat.key, stat.unit, command, result)
			}
			metrics[stat.key] = metric
			entry := diagnostic(command, result)
			if result.Status == "ok" && metric.State == h.Unavailable {
				entry.Result = "invalid output"
			}
			diagnostics = append(diagnostics, entry)
			if detected.Kind == h.VMware && stat.key != h.Shares &&
				(metric.State == h.Measured || metric.State == h.Unlimited) {
				*detected = h.Detection{Kind: h.ESXi, Evidence: "VMware Toolbox returned an ESX-only memory statistic"}
			}
		}
	}
	return diagnostics
}

func diagnostic(command string, result probe.Result) h.Diagnostic {
	return h.Diagnostic{Command: command, Result: result.Status,
		Output: SafeRaw(command, result.Output), PrivateOutput: result.Output}
}

func parseResult(key, unit, source string, result probe.Result) h.Metric {
	output := strings.TrimSpace(result.Output)
	if result.Status != "ok" {
		message := strings.ToLower(output)
		switch {
		case result.Status == "tool failed" && (strings.Contains(message, "unknown stat") ||
			strings.Contains(message, "unrecognized") || strings.Contains(message, "not supported") || strings.Contains(message, "does not support") ||
			strings.Contains(message, "unsupported") || strings.Contains(message, "invalid subcommand") ||
			strings.Contains(message, "unknown subcommand") || strings.Contains(message, "unknown command") ||
			(key == h.Shares && strings.Contains(message, "usage:"))):
			return h.Missing(h.Unsupported, unit, "VMware guest interface does not expose this statistic")
		case result.Status == "tool failed" && (strings.Contains(message, "access denied") ||
			strings.Contains(message, "permission denied")):
			return h.Missing(h.Unavailable, unit, "permission denied")
		default:
			return h.Missing(h.Unavailable, unit, result.Status)
		}
	}

	value, unlimited, err := parseStat(key, output)
	if err != nil {
		return h.Missing(h.Unavailable, unit, err.Error())
	}
	if unlimited {
		return h.Metric{State: h.Unlimited, Unit: unit, Source: source}
	}
	return h.Reading(value, unit, source)
}

func parseStat(key, output string) (uint64, bool, error) {
	invalid := errors.New("unexpected VMware statistic output")
	if key == h.Shares {
		if !safeSharesOutput.MatchString(output) {
			return 0, false, invalid
		}
		value, err := strconv.ParseUint(strings.Fields(output)[0], 10, 64)
		if err != nil {
			return 0, false, invalid
		}
		return value, false, nil
	}

	if !safeMemoryOutput.MatchString(output) {
		return 0, false, invalid
	}
	quantity := strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(strings.ToLower(output), "mib"), "mb"))
	if key == h.Limit && (quantity == "unlimited" || quantity == "-1") {
		return 0, true, nil
	}
	value, err := strconv.ParseUint(quantity, 10, 32)
	if err != nil || (value == 4294967295 && key != h.Limit) {
		return 0, false, invalid
	}
	if value == 4294967295 {
		return 0, true, nil
	}
	return value * mib, false, nil
}
