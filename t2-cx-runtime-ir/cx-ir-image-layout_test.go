package ir

import (
	"testing"
	"unsafe"
)

func TestFunctionalInstrSize(t *testing.T) {
	if size := unsafe.Sizeof(CxIrInstruction{}); size != CxIrInstructionSizeBytes {
		t.Fatalf("Instr is %d bytes, want %d", size, CxIrInstructionSizeBytes)
	}
}
