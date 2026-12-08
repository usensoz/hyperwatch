// Package hypervisor defines the observations shared by collectors and consumers.
package hypervisor

import "time"

type Kind string

const (
	ESXi        Kind = "VMware ESXi"
	Workstation Kind = "VMware Workstation"
	VMware      Kind = "VMware (product unknown)"
	HyperV      Kind = "Microsoft Hyper-V"
	KVM         Kind = "KVM/QEMU"
	VirtualBox  Kind = "VirtualBox"
	BareMetal   Kind = "Bare metal"
	Unknown     Kind = "Unknown"
)

func (k Kind) IsVMware() bool {
	return k == VMware || k == ESXi || k == Workstation
}

type Detection struct {
	Kind     Kind   `json:"kind"`
	Evidence string `json:"evidence"`
}

type Availability string

const (
	Measured    Availability = "measured"
	Unlimited   Availability = "unlimited"
	Unsupported Availability = "unsupported"
	Unavailable Availability = "unavailable"
)

type Metric struct {
	State  Availability `json:"state"`
	Value  *uint64      `json:"value,omitempty"`
	Unit   string       `json:"unit"`
	Source string       `json:"source,omitempty"`
	Reason string       `json:"reason,omitempty"`
}

func Reading(value uint64, unit, source string) Metric {
	return Metric{State: Measured, Value: &value, Unit: unit, Source: source}
}

func Missing(state Availability, unit, reason string) Metric {
	return Metric{State: state, Unit: unit, Reason: reason}
}

type Diagnostic struct {
	Command       string `json:"command"`
	Result        string `json:"result"`
	Output        string `json:"output,omitempty"`
	PrivateOutput string `json:"-"`
}

const (
	Configured  = "configured_guest_ram"
	GuestTotal  = "guest_visible_ram"
	Available   = "guest_available_ram"
	Reservation = "memory_reservation"
	Limit       = "memory_limit"
	Balloon     = "memory_balloon"
	Swap        = "hypervisor_swap"
	Shares      = "memory_shares"
)

var Metrics = []struct{ Key, Label string }{
	{Configured, "Configured Guest RAM"},
	{GuestTotal, "Guest-Visible RAM"},
	{Available, "Guest Available RAM"},
	{Reservation, "Memory Reservation"},
	{Limit, "Memory Limit"},
	{Balloon, "Ballooned Memory"},
	{Swap, "Hypervisor Swap"},
	{Shares, "Memory Shares"},
}

type Sample struct {
	Time        time.Time         `json:"timestamp"`
	Zone        string            `json:"timezone"`
	OS          string            `json:"operating_system"`
	Hypervisor  Detection         `json:"hypervisor"`
	Metrics     map[string]Metric `json:"metrics"`
	Diagnostics []Diagnostic      `json:"diagnostics,omitempty"`
}
