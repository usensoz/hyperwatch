//go:build amd64 || 386

package detection

import (
	"encoding/binary"
	"strings"
)

func cpuid(leaf uint32) (a, b, c, d uint32)

func cpuSignals() Signals {
	_, _, features, _ := cpuid(1)
	s := Signals{CPUAvailable: true, HypervisorBit: features&(1<<31) != 0}
	if s.HypervisorBit {
		max, b, c, d := cpuid(0x40000000)
		if max >= 0x40000000 && max < 0x40010000 {
			var signature [12]byte
			binary.LittleEndian.PutUint32(signature[0:4], b)
			binary.LittleEndian.PutUint32(signature[4:8], c)
			binary.LittleEndian.PutUint32(signature[8:12], d)
			s.CPU = strings.TrimRight(string(signature[:]), "\x00 ")
		}
	}
	return s
}
