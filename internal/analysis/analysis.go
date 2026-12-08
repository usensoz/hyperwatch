// Package analysis evaluates observations without asserting a host-side cause.
package analysis

import (
	"math"

	h "github.com/usensoz/hyperwatch/internal/hypervisor"
)

type Severity string

const (
	Healthy  Severity = "HEALTHY"
	Warning  Severity = "WARNING"
	Critical Severity = "CRITICAL"
	Unknown  Severity = "UNKNOWN"
)

type Thresholds struct {
	BalloonWarning  float64 `json:"balloon_warning_percent"`
	BalloonCritical float64 `json:"balloon_critical_percent"`
	GuestWarning    float64 `json:"guest_warning_percent"`
	GuestCritical   float64 `json:"guest_critical_percent"`
	SwapWarning     uint64  `json:"swap_warning_mib"`
	SwapCritical    uint64  `json:"swap_critical_mib"`
}

type Finding struct {
	Code  string   `json:"code"`
	Level Severity `json:"severity"`
	Text  string   `json:"message"`
}

type Assessment struct {
	Severity         Severity   `json:"severity"`
	BalloonPercent   *float64   `json:"balloon_percent"`
	ReservedPercent  *float64   `json:"reserved_percent"`
	GuestUtilization *float64   `json:"guest_utilization_percent"`
	RatioBasis       string     `json:"hypervisor_ratio_basis,omitempty"`
	Swapping         string     `json:"hypervisor_swapping"`
	Findings         []Finding  `json:"findings"`
	PossibleCause    string     `json:"inferred_cause,omitempty"`
	Recommendations  []string   `json:"recommendations"`
	Thresholds       Thresholds `json:"thresholds"`
}

func Evaluate(s h.Sample, thresholds Thresholds) Assessment {
	a := Assessment{
		Severity: Unknown, Swapping: "unknown",
		Findings: []Finding{}, Recommendations: []string{}, Thresholds: thresholds,
	}
	configured := s.Metrics[h.Configured].Value
	total := s.Metrics[h.GuestTotal].Value
	available := s.Metrics[h.Available].Value
	if total != nil && available != nil && *total > 0 && *available <= *total {
		used := *total - *available
		a.GuestUtilization = ratio(&used, total)
	}

	basis, basisKey := configured, h.Configured
	if basis == nil {
		basis, basisKey = total, h.GuestTotal
	}
	balloon := s.Metrics[h.Balloon].Value
	reservation := s.Metrics[h.Reservation].Value
	a.BalloonPercent = ratio(balloon, basis)
	a.ReservedPercent = ratio(reservation, basis)
	if a.BalloonPercent != nil || a.ReservedPercent != nil {
		a.RatioBasis = basisKey
	}

	swap := s.Metrics[h.Swap].Value
	if s.Metrics[h.Swap].State == h.Unsupported {
		a.Swapping = "unsupported"
	}
	if swap != nil {
		a.Swapping = "inactive"
		if *swap > 0 {
			a.Swapping = "active"
		}
	}
	if a.GuestUtilization != nil && (s.Hypervisor.Kind == h.BareMetal ||
		(a.BalloonPercent != nil && swap != nil && reservation != nil &&
			(s.Metrics[h.Limit].State == h.Measured || s.Metrics[h.Limit].State == h.Unlimited))) {
		a.Severity = Healthy
	}

	if reservation != nil && *reservation == 0 {
		a.add("no_reservation", Warning, "VMware reports zero configured memory reservation. Review the reservation required by your service.")
	}
	limit := s.Metrics[h.Limit].Value
	if configured != nil && limit != nil && *limit < *configured {
		a.add("memory_cap", Warning, "The VMware memory limit is below firmware-reported guest capacity.")
	}
	if balloon != nil && *balloon > 0 && a.BalloonPercent == nil {
		a.add("balloon_unscaled", Warning, "VMware reports active ballooning. A memory denominator could not be measured.")
	}
	if level := thresholdLevel(a.BalloonPercent, thresholds.BalloonWarning, thresholds.BalloonCritical); level != Healthy {
		a.add("balloon_pressure", level, "VMware ballooned memory meets a configured threshold.")
	}
	if swap != nil && *swap > 0 {
		swapMiB := float64(*swap) / (1024 * 1024)
		if level := thresholdLevel(&swapMiB, float64(thresholds.SwapWarning), float64(thresholds.SwapCritical)); level != Healthy {
			a.add("hypervisor_swap", level, "VMware hypervisor swap meets a configured threshold.")
		}
	}
	if level := thresholdLevel(a.GuestUtilization, thresholds.GuestWarning, thresholds.GuestCritical); level != Healthy {
		a.add("guest_pressure", level, "Guest memory utilization meets a configured threshold.")
		a.Recommendations = append(a.Recommendations, "Check guest workload memory use and available memory over the affected period.")
	}

	if (balloon != nil && *balloon > 0) || (swap != nil && *swap > 0) {
		a.PossibleCause = "Host memory contention, a VM memory cap or resource-pool policy may contribute to reclamation. The guest cannot determine the exact host-side cause."
		a.Recommendations = append(a.Recommendations, "Ask your provider to correlate the measurements with host memory pressure, VM limits, reservations and resource-pool settings.")
	} else if (reservation != nil && *reservation == 0) || (configured != nil && limit != nil && *limit < *configured) {
		a.Recommendations = append(a.Recommendations, "Confirm that the measured memory reservation and limit match your service requirements.")
	}
	if a.Severity == Unknown {
		a.Recommendations = append(a.Recommendations, "Review metric availability and request host-side statistics if the guest cannot observe reclamation.")
	}
	return a
}

func ratio(value, base *uint64) *float64 {
	if value == nil || base == nil || *base == 0 {
		return nil
	}
	percent := float64(*value) / float64(*base) * 100
	return &percent
}

func thresholdLevel(value *float64, warning, critical float64) Severity {
	switch {
	case value == nil:
		return Healthy
	case *value >= critical:
		return Critical
	case *value >= warning:
		return Warning
	default:
		return Healthy
	}
}

func (a *Assessment) add(code string, level Severity, message string) {
	a.Findings = append(a.Findings, Finding{Code: code, Level: level, Text: message})
	if a.Severity != Critical {
		a.Severity = level
	}
}

func (t Thresholds) Valid() bool {
	return validPercent(t.BalloonWarning, t.BalloonCritical) &&
		validPercent(t.GuestWarning, t.GuestCritical) &&
		t.SwapWarning > 0 && t.SwapWarning <= t.SwapCritical && t.SwapCritical <= 4294967294
}

func validPercent(warning, critical float64) bool {
	return !math.IsNaN(warning) && !math.IsNaN(critical) && warning > 0 &&
		warning <= critical && critical <= 100
}
