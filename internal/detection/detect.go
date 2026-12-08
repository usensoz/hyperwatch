// Package detection classifies guest-visible firmware and CPU indicators.
package detection

import (
	"strings"

	"github.com/usensoz/hyperwatch/internal/hypervisor"
)

type Signals struct {
	Vendor          string
	Model           string
	BIOS            string
	CPU             string
	HypervisorBit   bool
	CPUAvailable    bool
	VirtualFirmware bool
}

func Detect() hypervisor.Detection { return Classify(platformSignals()) }

func Classify(s Signals) hypervisor.Detection {
	firmware := strings.ToLower(strings.Join([]string{s.Vendor, s.Model, s.BIOS}, " "))
	cpu := strings.ToLower(s.CPU)

	// SMBIOS identifies the outer guest even when enlightened KVM exposes
	// a Hyper-V-compatible CPU interface or a guest enables nested Hyper-V.
	switch {
	case strings.Contains(firmware, "esxi"), strings.Contains(firmware, "esx server"):
		return detected(hypervisor.ESXi, "firmware names VMware ESXi")
	case strings.Contains(firmware, "vmware workstation"):
		return detected(hypervisor.Workstation, "firmware names VMware Workstation")
	case strings.Contains(firmware, "vmware"):
		return detected(hypervisor.VMware, "VMware firmware signature")
	case strings.Contains(firmware, "virtualbox"), strings.Contains(firmware, "innotek"), strings.Contains(firmware, "vbox"):
		return detected(hypervisor.VirtualBox, "VirtualBox firmware signature")
	case strings.Contains(firmware, "qemu"), strings.Contains(firmware, "kvm"):
		return detected(hypervisor.KVM, "KVM/QEMU firmware signature")
	case strings.Contains(firmware, "microsoft") && strings.Contains(firmware, "virtual machine"):
		return detected(hypervisor.HyperV, "Microsoft Virtual Machine firmware signature")
	}

	switch cpu {
	case "vmwarevmware":
		return detected(hypervisor.VMware, "VMware CPUID signature")
	case "microsoft hv":
		// A physical Windows machine can expose this leaf with Hyper-V or VBS.
		return detected(hypervisor.Unknown, "Hyper-V CPU interface present; guest firmware unconfirmed")
	case "kvmkvmkvm", "tcgtcgtcgtcg":
		return detected(hypervisor.KVM, "KVM/QEMU CPUID signature")
	case "vboxvboxvbox":
		return detected(hypervisor.VirtualBox, "VirtualBox CPUID signature")
	}

	if s.HypervisorBit || s.VirtualFirmware {
		return detected(hypervisor.Unknown, "virtualization indicator present; vendor unconfirmed")
	}
	if s.CPUAvailable && credibleFirmware(s.Vendor) && credibleFirmware(s.Model) {
		return detected(hypervisor.BareMetal, "hardware firmware present with no CPU hypervisor flag; best effort")
	}
	return detected(hypervisor.Unknown, "insufficient guest-visible detection evidence")
}

func detected(kind hypervisor.Kind, evidence string) hypervisor.Detection {
	return hypervisor.Detection{Kind: kind, Evidence: evidence}
}

func credibleFirmware(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "none", "unknown", "default string", "system manufacturer", "system product name", "to be filled by o.e.m.", "not specified":
		return false
	default:
		return true
	}
}
