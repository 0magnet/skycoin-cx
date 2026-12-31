package ast

import (
	"bytes"
	"testing"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// The initial memory of a program and the memory of its run read as one plain
// array does, whatever the order of the writes.
func TestFunctionalProgramMemoryInitialWrites(t *testing.T) {
	writes := []struct {
		address valuetypes.CxMemoryAddress
		written []byte
	}{{40, []byte{0, 0, 0}}, {20, []byte{0, 1, 2, 0}}, {30, []byte{3}}, {10, []byte{4, 0}}, {21, []byte{0, 5}}, {60, make([]byte, 8)}}
	want := make([]byte, 68)
	prgrm := &CXProgram{ProgramMemoryInitial: ProgramMemoryInitial{ProgramMemoryInitialSizeBytes: 50}}
	for _, write := range writes {
		copy(want[write.address:], write.written)
		prgrm.ProgramMemoryBytesWriteFon(write.address, write.written)
	}
	initial := &prgrm.ProgramMemoryInitial
	if initial.ProgramMemoryInitialSizeBytes != 68 || len(initial.ProgramMemoryInitialBytes) != 21 {
		t.Errorf("the initial memory has %d bytes and stores %d, want 68 and 21", initial.ProgramMemoryInitialSizeBytes, len(initial.ProgramMemoryInitialBytes))
	}
	for address := range want {
		if got := prgrm.ProgramMemoryBytesMakeFof(valuetypes.CxMemoryAddress(address), 1); got[0] != want[address] {
			t.Errorf("byte %d is %d, want %d", address, got[0], want[address])
		}
	}
	programMemoryStartFon(prgrm, 100)
	if !bytes.Equal(prgrm.Memory, want) || !bytes.Equal(prgrm.ProgramMemoryBytesMakeFof(0, 68), want) {
		t.Errorf("the run begins with %v, want %v", prgrm.Memory, want)
	}
}
