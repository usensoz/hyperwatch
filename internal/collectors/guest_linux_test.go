package collectors

import (
	"encoding/binary"
	"testing"
)

func TestDMIMemoryInventory(t *testing.T) {
	record := make([]byte, 34)
	record[0], record[1] = 17, 32
	binary.LittleEndian.PutUint16(record[12:14], 0x7fff)
	binary.LittleEndian.PutUint32(record[28:32], 20480)
	if value, ok := dmiMemory(record); !ok || value != 20480*mib {
		t.Fatalf("SMBIOS inventory: %d, %t", value, ok)
	}
	binary.LittleEndian.PutUint16(record[12:14], 0xffff)
	if _, ok := dmiMemory(record); ok {
		t.Fatal("accepted unknown device size")
	}
	if _, ok := dmiMemory(record[:20]); ok {
		t.Fatal("accepted truncated inventory")
	}
}
