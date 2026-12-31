package ir

import "testing"

// Both callers check CxIrImageCheckLabelWordCountComputeFof before CxIrImageCheckFon, so no image
// reaches it with a function longer than the labels.
func TestUnreachableAssertImageCheckLabelsShort(t *testing.T) {
	image := CxIrImage{
		CxIrImageFunctions:      []CxIrFunction{{CxIrFunctionCode: append(make([]CxIrInstruction, 64), CxIrInstruction{CxIrInstructionOpcode: OpcodeReturn}), CxIrFunctionFrameSizeBytes: 8}},
		CxIrImageStackSizeBytes: 64, CxIrImageInitialMemoryStart: 64, CxIrImageInitialMemory: make([]byte, 16),
		CxIrImageEntryMain: 0, CxIrImageEntryInit: CxIrImageFunctionIndexNone,
	}
	if problem := CxIrImageCheckFon(&image, make([]uint64, 1)); problem != CxIrImageCheckProblemFunctionTooLong {
		t.Errorf("a function longer than the labels: problem %d", problem)
	}
}
