package cx

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"

	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
)

// programRunMemoryLimits are the heap and stack sizes of opcodetable, which
// the flags of a SourceFilesExecuteFon change for its own program only.
type programRunMemoryLimits struct {
	programRunMemoryLimitsHeapInitialSizeBytes valuetypes.CxMemoryAddress
	programRunMemoryLimitsHeapMaximumSizeBytes valuetypes.CxMemoryAddress
	programRunMemoryLimitsStackSizeBytes       valuetypes.CxMemoryAddress
	programRunMemoryLimitsHeapFreeRatioMinimum float32
	programRunMemoryLimitsHeapFreeRatioMaximum float32
}

func programRunMemoryLimitsOf() programRunMemoryLimits {
	return programRunMemoryLimits{opcodetable.HeapSizeInit, opcodetable.HeapSizeMaxBytes, opcodetable.StackSizeBytes, opcodetable.MinHeapFreeRatio, opcodetable.MaxHeapFreeRatio}
}

// programRunMemoryLimitsSet puts limits back into opcodetable. It writes only
// what differs, so a run that reads opcodetable races with nothing when the
// flags set none.
func programRunMemoryLimitsSet(limits programRunMemoryLimits) {
	if programRunMemoryLimitsOf() == limits {
		return
	}
	opcodetable.HeapSizeInit = limits.programRunMemoryLimitsHeapInitialSizeBytes
	opcodetable.HeapSizeMaxBytes = limits.programRunMemoryLimitsHeapMaximumSizeBytes
	opcodetable.StackSizeBytes = limits.programRunMemoryLimitsStackSizeBytes
	opcodetable.MinHeapFreeRatio = limits.programRunMemoryLimitsHeapFreeRatioMinimum
	opcodetable.MaxHeapFreeRatio = limits.programRunMemoryLimitsHeapFreeRatioMaximum
}
