// Package cxiropcodes holds the old loop form of the cxir library, the
// opcodes of opcodetable.OpcodeGroupCxir (decision D153). They read the
// image of the running program, which the old loop lowers once before the
// run, and build, encode, decode and run images in an ir.CxIrImageStore whose
// room is fixed before the run. The vm runs the same store itself.
package cxiropcodes

import (
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	"github.com/skycoin/skycoin-cx/t2-cx-runtime-ir"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	vm "github.com/skycoin/skycoin-cx/t3-cx-runtime-vm"
)

// LibraryState is the state of the cxir library in one run, see D139
// on #412. LibraryImageCurrent is the image of the running program, nil
// when it does not lower.
type LibraryState struct {
	LibraryImageStore   *ir.CxIrImageStore
	LibraryImageRunner  *vm.CxIrImageExecutor
	LibraryImageCurrent *ir.CxIrImage
}

// LibraryStateRelease drops the images.
func (state *LibraryState) LibraryStateRelease() {
	*state = LibraryState{}
}

// LibraryStateOf returns the cxir state of the run of prgrm, an empty one
// when nothing prepared it.
func LibraryStateOf(prgrm *ast.CXProgram) *LibraryState {
	state, found := prgrm.ProgramRun.CxIrRunState.CxRunStateLibraries[opcodetable.LibraryCodeCxir].(*LibraryState)
	if !found {
		state = &LibraryState{}
		prgrm.ProgramRun.CxIrRunState.CxRunStateLibraries[opcodetable.LibraryCodeCxir] = state
	}
	return state
}

// LibraryPrepare makes the store and runner of prgrm, a program that enables
// operations, before the old loop runs it. current is its image, nil when
// it has none.
func LibraryPrepare(prgrm *ast.CXProgram, current *ir.CxIrImage, operations *opcodetable.OpcodeSet) {
	store := ir.CxIrImageStoreMakeFof(ir.CxIrImageStoreRoomDefault)
	if current != nil {
		store.CxIrImageStoreCurrentImageSetFon(current)
	}
	*LibraryStateOf(prgrm) = LibraryState{LibraryImageStore: store, LibraryImageRunner: vm.CxIrImageExecutorMakeFof(store, operations), LibraryImageCurrent: current}
}

// cxValueBytes returns the memory of a value or buffer input, nil when it
// lies outside memory.
func cxValueBytes(prgrm *ast.CXProgram, cxValue *ast.CXValue) []byte {
	end := uint64(cxValue.Offset) + uint64(cxValue.SizeBytes)
	if end > uint64(len(prgrm.Memory)) {
		return nil
	}
	return prgrm.Memory[cxValue.Offset:end]
}

// outputWriterOf returns what writes the output of an image the old loop
// runs for prgrm to its standard output. A failed write is ignored, as the
// prints of the old loop ignore it.
func outputWriterOf(prgrm *ast.CXProgram) func(text []byte) {
	return func(text []byte) {
		if _, err := prgrm.ProgramStdoutWriterOf().Write(text); err != nil {
			return
		}
	}
}

func store(prgrm *ast.CXProgram) *ir.CxIrImageStore {
	return LibraryStateOf(prgrm).LibraryImageStore
}

func current(prgrm *ast.CXProgram) *ir.CxIrImage {
	return LibraryStateOf(prgrm).LibraryImageCurrent
}

func OpCxIrImageRunningReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, store(prgrm).CxIrImageStoreCurrentImageGidReadFon(current(prgrm)))
}

func OpCxIrImageCreateFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, store(prgrm).CxIrImageStoreImageCreateFon())
}

func OpCxIrImageFunctionCountReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, store(prgrm).CxIrImageStoreFunctionCountReadFof(current(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxIrImageMainFunctionIndexReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, store(prgrm).CxIrImageStoreMainFunctionIndexReadFof(current(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxIrImageInitializationFunctionIndexReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, store(prgrm).CxIrImageStoreInitializationFunctionIndexReadFof(current(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxIrImageStackSizeInBytesReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, store(prgrm).CxIrImageStoreStackSizeInBytesReadFof(current(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxIrImageInitialMemoryStartAddressReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, store(prgrm).CxIrImageStoreSegmentStartReadFof(current(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxIrImageInitialMemoryBytesReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, store(prgrm).CxIrImageStoreSegmentBytesReadFon(current(prgrm), inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm), cxValueBytes(prgrm, &inputs[2])))
}

func OpCxIrImageInitialMemoryBytesWriteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, store(prgrm).CxIrImageStoreSegmentBytesWriteFon(inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm), cxValueBytes(prgrm, &inputs[2])))
}

func OpCxIrImageToFileBytesEncodeFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, store(prgrm).CxIrImageStoreImageToFileBytesEncodeFon(current(prgrm), inputs[0].I64Get(prgrm), cxValueBytes(prgrm, &inputs[1])))
}

// OpCxIrImageFromFileBytesDecodeFon decodes the first bufferUsedBytes bytes of the buffer,
// -1 when bufferUsedBytes is outside it.
func OpCxIrImageFromFileBytesDecodeFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	buffer, bufferUsedBytes := cxValueBytes(prgrm, &inputs[0]), inputs[1].I32Get(prgrm)
	if bufferUsedBytes < 0 || int(bufferUsedBytes) > len(buffer) {
		outputs[0].I64Set(prgrm, -1)
		return
	}
	outputs[0].I64Set(prgrm, store(prgrm).CxIrImageStoreImageFromFileBytesDecodeFon(buffer[:bufferUsedBytes]))
}

// OpCxIrImageExecuteFon runs the image to its end, its prints after the
// prints of the program so far.
func OpCxIrImageExecuteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, LibraryStateOf(prgrm).LibraryImageRunner.CxIrImageExecuteFon(current(prgrm), inputs[0].I64Get(prgrm), &prgrm.ProgramRun.CxIrRunTerminal, prgrm.ProgramRun.CxIrRunNet, &prgrm.ProgramRun.CxIrRunFiles, &prgrm.ProgramRun.CxIrRunState, prgrm.ProgramRun.CxIrRunHostReference, outputWriterOf(prgrm)))
}

func OpCxIrFunctionNameGidReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, store(prgrm).CxIrImageStoreFunctionNameGidReadFof(current(prgrm), inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpCxIrFunctionFrameSizeInBytesReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, store(prgrm).CxIrImageStoreFunctionFrameSizeInBytesReadFof(current(prgrm), inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpCxIrFunctionInputCountReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, store(prgrm).CxIrImageStoreFunctionInputCountReadFof(current(prgrm), inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpCxIrFunctionInputSlotReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, store(prgrm).CxIrImageStoreFunctionInputSlotReadFon(current(prgrm), inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm), inputs[2].I32Get(prgrm), cxValueBytes(prgrm, &inputs[3])))
}

func OpCxIrFunctionOutputCountReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, store(prgrm).CxIrImageStoreFunctionOutputCountReadFof(current(prgrm), inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpCxIrFunctionOutputSlotReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, store(prgrm).CxIrImageStoreFunctionOutputSlotReadFon(current(prgrm), inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm), inputs[2].I32Get(prgrm), cxValueBytes(prgrm, &inputs[3])))
}

func OpCxIrFunctionLocalVariableCountReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, store(prgrm).CxIrImageStoreFunctionLocalVariableCountReadFof(current(prgrm), inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpCxIrFunctionLocalVariableReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, store(prgrm).CxIrImageStoreFunctionLocalVariableReadFon(current(prgrm), inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm), inputs[2].I32Get(prgrm), cxValueBytes(prgrm, &inputs[3])))
}

func OpCxIrFunctionAppendFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, store(prgrm).CxIrImageStoreFunctionAppendFon(inputs[0].I64Get(prgrm), inputs[1].I64Get(prgrm), inputs[2].I32Get(prgrm)))
}

func OpCxIrFunctionInstructionCountReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, store(prgrm).CxIrImageStoreFunctionInstructionCountReadFof(current(prgrm), inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpCxIrFunctionInstructionReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, store(prgrm).CxIrImageStoreFunctionInstructionReadFon(current(prgrm), inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm), inputs[2].I32Get(prgrm), cxValueBytes(prgrm, &inputs[3])))
}

func OpCxIrFunctionInstructionWriteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, store(prgrm).CxIrImageStoreFunctionInstructionWriteFon(inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm), inputs[2].I32Get(prgrm), cxValueBytes(prgrm, &inputs[3])))
}

func OpCxIrFunctionInstructionAppendFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, store(prgrm).CxIrImageStoreFunctionInstructionAppendFon(inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm), cxValueBytes(prgrm, &inputs[2])))
}

func OpCxIrOpcodeNameGidReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, store(prgrm).CxIrImageStoreOpcodeNameGidReadFon(inputs[0].I32Get(prgrm)))
}

func OpCxIrOpcodeByNameFindFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, store(prgrm).CxIrImageStoreOpcodeByNameGidFindFof(inputs[0].I64Get(prgrm)))
}

func OpCxIrOpcodeLibraryRequiredCheckFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].BoolSet(prgrm, ir.CxIrImageStoreOpcodeOfLibraryCheckFof(inputs[0].I32Get(prgrm)))
}

func OpCxIrFunctionSourceLineAtProgramCounterReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, store(prgrm).CxIrImageStoreSourceLineAtProgramCounterReadFon(current(prgrm), inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm), inputs[2].I32Get(prgrm), cxValueBytes(prgrm, &inputs[3])))
}

func OpCxIrImageSourceFileNameGidReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, store(prgrm).CxIrImageStoreSourceFileNameGidReadFof(current(prgrm), inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpCxIrImageMainFunctionIndexSetFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, store(prgrm).CxIrImageStoreMainFunctionIndexSetFon(inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpCxIrImageLocalVariableNameGidReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, store(prgrm).CxIrImageStoreLocalVariableNameGidReadFof(current(prgrm), inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm)))
}

// OpCxStringPoolTextAppendFon names the first bufferUsedBytes bytes of the buffer, 0
// when bufferUsedBytes is outside it.
func OpCxStringPoolTextAppendFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	buffer, bufferUsedBytes := cxValueBytes(prgrm, &inputs[0]), inputs[1].I32Get(prgrm)
	if bufferUsedBytes < 0 || int(bufferUsedBytes) > len(buffer) {
		outputs[0].I64Set(prgrm, 0)
		return
	}
	outputs[0].I64Set(prgrm, store(prgrm).CxIrImageStoreStringPoolTextAppendFon(buffer[:bufferUsedBytes]))
}

func OpCxStringPoolTextReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, store(prgrm).CxIrImageStoreStringPoolTextReadFon(inputs[0].I64Get(prgrm), cxValueBytes(prgrm, &inputs[1])))
}

// OpCxIrImageReleaseFon frees a writable image for the next create,
// decode or compile, 0 or -1 (D152).
func OpCxIrImageReleaseFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, store(prgrm).CxIrImageStoreImageReleaseFon(inputs[0].I64Get(prgrm)))
}
