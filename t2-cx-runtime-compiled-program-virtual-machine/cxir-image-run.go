package vm

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
)

// ImageRunMemoryMax is the most memory an image sys/cxir runs may use, its
// stack, data segment and scratch. The machine that runs it is this size,
// made before the run (decision D153).
const ImageRunMemoryMax = 2 << 20

// cxirRun runs OpcodeCxirCxProgramImageRun on the block at sp. The image
// prints into the output of machine, so a full output or a flush stops
// machine at this instruction, which goes on with the image when the caller
// resumes.
func (machine *CxIrVirtualMachine) cxirRun() CxIrRunStopCode {
	sp := machine.CxIrVirtualMachineStackPointer
	runner := machine.CxIrVirtualMachineImageRunner
	if runner == nil {
		valuetypes.I32Write(machine.CxIrVirtualMachineMemory, valuetypes.CxMemoryAddress(sp+8), -1)
		return stopSlow
	}
	if !runner.cxIrImageExecutorActive && !runner.imageRunnerStart(machine.CxIrVirtualMachineImage, valuetypes.I64Read(machine.CxIrVirtualMachineMemory, valuetypes.CxMemoryAddress(sp))) {
		valuetypes.I32Write(machine.CxIrVirtualMachineMemory, valuetypes.CxMemoryAddress(sp+8), -1)
		return stopSlow
	}
	child := &runner.cxIrImageExecutorMachine
	child.CxIrVirtualMachineStopRequested = machine.CxIrVirtualMachineStopRequested
	child.CxIrVirtualMachineInterruptRequested = machine.CxIrVirtualMachineInterruptRequested
	child.CxIrVirtualMachineInterruptServe = machine.CxIrVirtualMachineInterruptServe
	child.CxIrVirtualMachineTerminal = machine.CxIrVirtualMachineTerminal
	child.CxIrVirtualMachineNet = machine.CxIrVirtualMachineNet
	child.CxIrVirtualMachineRunState = machine.CxIrVirtualMachineRunState
	child.CxIrVirtualMachineClockCxAbiCxIrRunHostReference = machine.CxIrVirtualMachineClockCxAbiCxIrRunHostReference
	child.machineFilesSet(machine.CxIrVirtualMachineFiles)
	child.CxIrVirtualMachineHeapFreeRatioMinimum = machine.CxIrVirtualMachineHeapFreeRatioMinimum
	child.CxIrVirtualMachineHeapFreeRatioMaximum = machine.CxIrVirtualMachineHeapFreeRatioMaximum
	child.CxIrVirtualMachineOutput = machine.CxIrVirtualMachineOutput
	stop, done, code := runner.imageRunnerResume()
	machine.CxIrVirtualMachineOutput = child.CxIrVirtualMachineOutput
	if !done {
		machine.cxIrVirtualMachineResumeProgramCounter = machine.CxIrVirtualMachineProgramCounter
		return stop
	}
	valuetypes.I32Write(machine.CxIrVirtualMachineMemory, valuetypes.CxMemoryAddress(sp+8), code)
	return stopSlow
}

// cxirOpcodeRun runs the cxir opcode op on the block at offset, decision
// D153, with the images of store. current is the image the machine runs.
// Its frame is kilobytes, so it is never inlined into slow, whose stack every
// run carries and which overflowed the 4 KiB stack of cortex-m-qemu.
//
//go:noinline
func cxirOpcodeRun(op ir.CxIrOpcode, memory []byte, offset uint32, store *ir.CxIrImageStore, current *ir.CxIrImage) {
	block := cxirBlock{memory: memory, at: offset}
	if store == nil {
		return
	}
	switch op {
	case ir.OpcodeCxirCxProgramImageCurrentGet:
		block.i64Write(store.CxIrImageStoreCurrentImageGidReadFon(current))
	case ir.OpcodeCxirCxProgramImageCreate:
		block.i64Write(store.CxIrImageStoreImageCreateFon())
	case ir.OpcodeCxirCxProgramImageFunctionCountGet:
		block.i32Write(store.CxIrImageStoreFunctionCountReadFof(current, block.i64()))
	case ir.OpcodeCxirCxProgramImageEntryMainFunctionGet:
		block.i32Write(store.CxIrImageStoreMainFunctionIndexReadFof(current, block.i64()))
	case ir.OpcodeCxirCxProgramImageEntryInitFunctionGet:
		block.i32Write(store.CxIrImageStoreInitializationFunctionIndexReadFof(current, block.i64()))
	case ir.OpcodeCxirCxProgramImageStackSizeInBytesGet:
		block.i32Write(store.CxIrImageStoreStackSizeInBytesReadFof(current, block.i64()))
	case ir.OpcodeCxirCxProgramImageDataStartGet:
		block.i32Write(store.CxIrImageStoreSegmentStartReadFof(current, block.i64()))
	case ir.OpcodeCxirCxProgramImageDataRead:
		image, offset, buffer := block.i64(), block.i32(), block.bytes()
		block.i32Write(store.CxIrImageStoreSegmentBytesReadFon(current, image, offset, buffer))
	case ir.OpcodeCxirCxProgramImageDataWrite:
		image, offset, buffer := block.i64(), block.i32(), block.bytes()
		block.i32Write(store.CxIrImageStoreSegmentBytesWriteFon(image, offset, buffer))
	case ir.OpcodeCxirCxProgramImageFileEncode:
		image, buffer := block.i64(), block.bytes()
		block.i32Write(store.CxIrImageStoreImageToFileBytesEncodeFon(current, image, buffer))
	case ir.OpcodeCxirCxProgramImageFileDecode:
		buffer, bufferUsedBytes := block.bytes(), block.i32()
		imageGid := int64(-1)
		if bufferUsedBytes >= 0 && int(bufferUsedBytes) <= len(buffer) {
			imageGid = store.CxIrImageStoreImageFromFileBytesDecodeFon(buffer[:bufferUsedBytes])
		}
		block.i64Write(imageGid)
	case ir.OpcodeCxirCxProgramFunctionNameGet:
		image, function := block.i64(), block.i32()
		block.i64Write(store.CxIrImageStoreFunctionNameGidReadFof(current, image, function))
	case ir.OpcodeCxirCxProgramFunctionFrameSizeInBytesGet:
		image, function := block.i64(), block.i32()
		block.i32Write(store.CxIrImageStoreFunctionFrameSizeInBytesReadFof(current, image, function))
	case ir.OpcodeCxirCxProgramFunctionInputCountGet:
		image, function := block.i64(), block.i32()
		block.i32Write(store.CxIrImageStoreFunctionInputCountReadFof(current, image, function))
	case ir.OpcodeCxirCxProgramFunctionInputSlotRead:
		image, function, ordinal, slot := block.i64(), block.i32(), block.i32(), block.bytes()
		block.i32Write(store.CxIrImageStoreFunctionInputSlotReadFon(current, image, function, ordinal, slot))
	case ir.OpcodeCxirCxProgramFunctionOutputCountGet:
		image, function := block.i64(), block.i32()
		block.i32Write(store.CxIrImageStoreFunctionOutputCountReadFof(current, image, function))
	case ir.OpcodeCxirCxProgramFunctionOutputSlotRead:
		image, function, ordinal, slot := block.i64(), block.i32(), block.i32(), block.bytes()
		block.i32Write(store.CxIrImageStoreFunctionOutputSlotReadFon(current, image, function, ordinal, slot))
	case ir.OpcodeCxirCxProgramFunctionLocalCountGet:
		image, function := block.i64(), block.i32()
		block.i32Write(store.CxIrImageStoreFunctionLocalVariableCountReadFof(current, image, function))
	case ir.OpcodeCxirCxProgramFunctionLocalRead:
		image, function, ordinal, local := block.i64(), block.i32(), block.i32(), block.bytes()
		block.i32Write(store.CxIrImageStoreFunctionLocalVariableReadFon(current, image, function, ordinal, local))
	case ir.OpcodeCxirCxProgramFunctionAppend:
		image, functionNameGid, frameSizeBytes := block.i64(), block.i64(), block.i32()
		block.i32Write(store.CxIrImageStoreFunctionAppendFon(image, functionNameGid, frameSizeBytes))
	case ir.OpcodeCxirCxProgramFunctionInstructionCountGet:
		image, function := block.i64(), block.i32()
		block.i32Write(store.CxIrImageStoreFunctionInstructionCountReadFof(current, image, function))
	case ir.OpcodeCxirCxProgramFunctionInstructionRead:
		image, function, pc, instruction := block.i64(), block.i32(), block.i32(), block.bytes()
		block.i32Write(store.CxIrImageStoreFunctionInstructionReadFon(current, image, function, pc, instruction))
	case ir.OpcodeCxirCxProgramFunctionInstructionWrite:
		image, function, pc, instruction := block.i64(), block.i32(), block.i32(), block.bytes()
		block.i32Write(store.CxIrImageStoreFunctionInstructionWriteFon(image, function, pc, instruction))
	case ir.OpcodeCxirCxProgramFunctionInstructionAppend:
		image, function, instruction := block.i64(), block.i32(), block.bytes()
		block.i32Write(store.CxIrImageStoreFunctionInstructionAppendFon(image, function, instruction))
	case ir.OpcodeCxirCxOpcodeNameGet:
		block.i64Write(store.CxIrImageStoreOpcodeNameGidReadFon(block.i32()))
	case ir.OpcodeCxirCxOpcodeByNameGet:
		block.i32Write(store.CxIrImageStoreOpcodeByNameGidFindFof(block.i64()))
	case ir.OpcodeCxirCxOpcodeLibraryRequiredGet:
		required := ir.CxIrImageStoreOpcodeOfLibraryCheckFof(block.i32())
		wBool(memory, block.at, required)
	case ir.OpcodeCxirCxSourceLineAtProgramCounterRead:
		image, function, pc, line := block.i64(), block.i32(), block.i32(), block.bytes()
		block.i32Write(store.CxIrImageStoreSourceLineAtProgramCounterReadFon(current, image, function, pc, line))
	case ir.OpcodeCxirCxSourceFileNameGet:
		image, sourceFile := block.i64(), block.i32()
		block.i64Write(store.CxIrImageStoreSourceFileNameGidReadFof(current, image, sourceFile))
	case ir.OpcodeCxirCxProgramImageEntryMainFunctionSet:
		image, function := block.i64(), block.i32()
		block.i32Write(store.CxIrImageStoreMainFunctionIndexSetFon(image, function))
	case ir.OpcodeCxirCxProgramLocalNameGet:
		image, localName := block.i64(), block.i32()
		block.i64Write(store.CxIrImageStoreLocalVariableNameGidReadFof(current, image, localName))
	case ir.OpcodeCxirCxStringPoolTextAppend:
		buffer, bufferUsedBytes := block.bytes(), block.i32()
		textGid := int64(0)
		if bufferUsedBytes >= 0 && int(bufferUsedBytes) <= len(buffer) {
			textGid = store.CxIrImageStoreStringPoolTextAppendFon(buffer[:bufferUsedBytes])
		}
		block.i64Write(textGid)
	case ir.OpcodeCxirCxStringPoolTextRead:
		textGid, buffer := block.i64(), block.bytes()
		block.i32Write(store.CxIrImageStoreStringPoolTextReadFon(textGid, buffer))
	case ir.OpcodeCxirCxProgramImageRelease:
		block.i32Write(store.CxIrImageStoreImageReleaseFon(block.i64()))
	}
}
