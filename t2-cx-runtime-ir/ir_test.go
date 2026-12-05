package ir

import (
	"testing"
	"unsafe"
)

func TestFunctionalInstrSize(t *testing.T) {
	if size := unsafe.Sizeof(Instr{}); size != InstrSize {
		t.Fatalf("Instr is %d bytes, want %d", size, InstrSize)
	}
}
