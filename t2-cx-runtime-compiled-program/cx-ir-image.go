package ir

import (
	output "github.com/skycoin/skycoin-cx/t0-cx-runtime-program-output-writer"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
)

// CxIrImage is a program ready to run. CxIrImageFunctions is indexed like the compiler's
// function list, so a function id is the same in both. Memory is the stack,
// CxIrImageStackSizeBytes bytes from 0, then CxIrImageInitialMemory at CxIrImageInitialMemoryStart, then
// CxIrImageHeapSizeBytes bytes of heap, then CxIrImageTypeTable, then
// CxIrImageScratchSizeBytes bytes of scratch that only the machine sees. The scratch
// holds computed addresses and loaded values for one expression at a time.
// CxIrImageText holds the constant bytes OpcodePrintText writes. An entry is a
// function id or CxIrImageFunctionIndexNone. CxIrImageFunctionNames[i] names CxIrImageFunctions[i].
// CxIrImageReadOnly lists the literals of the data segment, sorted and apart,
// which no instruction writes.
type CxIrImage struct {
	CxIrImageFunctions          []CxIrFunction
	CxIrImageInitialMemory      []byte
	CxIrImageInitialMemoryStart uint32
	CxIrImageStackSizeBytes     uint32
	CxIrImageScratchSizeBytes   uint32
	CxIrImageText               []byte
	CxIrImageEntryInit          uint32
	CxIrImageEntryMain          uint32
	CxIrImageLines              []CxIrSourceLine
	CxIrImageFileNames          []CxIrImageNameText
	CxIrImageFunctionNames      []CxIrImageNameText
	CxIrImageLocalVariables     []CxIrLocalVariable
	CxIrImageLocalVariableNames []CxIrImageNameText
	CxIrImageReadOnly           []CxIrAddressRange

	// CxIrImageHeapSizeBytes is the heap cap, the bytes after the data segment the heap
	// grows to, and 0 for an image that never allocates. CxIrImageHeapSizeInit is
	// opcodetable.HeapSizeInit when it was lowered, the first heap size and the
	// floor a collection shrinks the heap to.
	CxIrImageHeapSizeBytes uint32
	CxIrImageHeapSizeInit  uint32
	// CxIrImageTypeTable is the type table of the reflect library in an image with
	// a heap. The heap must start where the data segment ends, so the table
	// lies after it. In an image without a heap it ends the data segment.
	CxIrImageTypeTable []byte

	// CxIrImageOperationsEnabled holds the library opcodes the run may call, as
	// CXProgram.ProgramOperationsEnabled. The loader refuses an image that
	// uses one outside it, so no instruction checks it (decision D119).
	CxIrImageOperationsEnabled opcodetable.OpcodeSet

	// CxIrImageOutputMode is how the prints reach the terminal. The lowering
	// adds OpcodeOutputHandOff for it, and the runner picks the writer of it
	// before the run, so no print tests it (decision D142).
	CxIrImageOutputMode output.CxIrRunOutputMode
}

// CxIrImageHeapStartReadFof returns the first byte after the data segment, where the
// heap starts.
func CxIrImageHeapStartReadFof(image *CxIrImage) uint32 {
	return image.CxIrImageInitialMemoryStart + uint32(len(image.CxIrImageInitialMemory))
}

// CxIrImageTypeTableStartReadFof returns the first byte of CxIrImageTypeTable, after the
// heap.
func CxIrImageTypeTableStartReadFof(image *CxIrImage) uint32 {
	return CxIrImageHeapStartReadFof(image) + image.CxIrImageHeapSizeBytes
}

// CxIrImageScratchSegmentStartReadFof returns the first byte of the scratch.
func CxIrImageScratchSegmentStartReadFof(image *CxIrImage) uint32 {
	return CxIrImageTypeTableStartReadFof(image) + uint32(len(image.CxIrImageTypeTable))
}
