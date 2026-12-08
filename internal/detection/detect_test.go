package detection

import (
	"testing"

	h "github.com/usensoz/hyperwatch/internal/hypervisor"
)

func TestClassify(t *testing.T) {
	for _, tc := range []struct {
		signals Signals
		want    h.Kind
	}{
		{Signals{BIOS: "VMware ESXi"}, h.ESXi},
		{Signals{Model: "VMware Workstation"}, h.Workstation},
		{Signals{Vendor: "VMware, Inc.", Model: "VMware Virtual Platform"}, h.VMware},
		{Signals{Vendor: "Microsoft Corporation", Model: "Virtual Machine"}, h.HyperV},
		{Signals{Model: "KVM", CPU: "Microsoft Hv", HypervisorBit: true}, h.KVM},
		{Signals{CPU: "TCGTCGTCGTCG", HypervisorBit: true}, h.KVM},
		{Signals{Vendor: "innotek GmbH", Model: "VirtualBox"}, h.VirtualBox},
		{Signals{Vendor: "Dell", Model: "PowerEdge", CPUAvailable: true}, h.BareMetal},
		{Signals{Vendor: "Dell", Model: "PowerEdge", CPU: "Microsoft Hv", HypervisorBit: true}, h.Unknown},
		{Signals{HypervisorBit: true}, h.Unknown},
		{Signals{}, h.Unknown},
	} {
		t.Run(string(tc.want), func(t *testing.T) {
			if got := Classify(tc.signals); got.Kind != tc.want {
				t.Fatalf("got %s, want %s; input: %+v", got.Kind, tc.want, tc.signals)
			}
		})
	}
}
