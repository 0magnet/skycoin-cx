package vm

import (
	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	runstate "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-state-outside-memory"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
)

// hostAbiBlockFieldSizeBytes is the size of an i64 of the block at sp.
const hostAbiBlockFieldSizeBytes = uint32(cxabi.CxAbiCommandStructFieldSizeBytes)

// hostAbiOpcodeRun runs the command or clock opcode at CxIrVirtualMachineProgramCounter. A command of
// fixed size has its operands after it, and one with bytes uses the block at sp.
// A machine without a host, as the one of sys/cxir, does not run it.
func (machine *CxIrVirtualMachine) hostAbiOpcodeRun() CxIrRunStopCode {
	code := machine.CxIrVirtualMachineImage.CxIrImageFunctions[machine.CxIrVirtualMachineFunction].CxIrFunctionCode
	in := &code[machine.CxIrVirtualMachineProgramCounter]
	op, offset := in.CxIrInstructionOpcode, machine.CxIrVirtualMachineStackPointer
	machine.cxIrVirtualMachineResumeProgramCounter = machine.CxIrVirtualMachineProgramCounter + 1
	if ir.OpcodeClock(op) {
		return machine.timeRead(op, in.CxIrInstructionC+machine.CxIrVirtualMachineFramePointer&-uint32(in.CxIrInstructionMode&ir.CxIrInstructionModeFrameC>>2))
	}
	reference := machine.CxIrVirtualMachineCxAbiCxIrRunHostReference
	if reference == nil {
		return machine.slowStop(CxIrRunStopCodeOpcodeInvalid)
	}
	if ir.OpcodeHostAbiFileCheckFof(op) {
		if machine.fileLogOutputFlushNeeded() {
			machine.cxIrVirtualMachineResumeProgramCounter = machine.CxIrVirtualMachineProgramCounter
			return CxIrRunStopCodeOutputFlush
		}
		previous := machine.CxIrVirtualMachineRunState.CxRunStateCodeSet(runstate.CxRunStateCodeHostCommandExecute)
		stop := machine.hostAbiCommandRun(reference, op, in.CxIrInstructionN, offset, code)
		machine.CxIrVirtualMachineRunState.CxRunStateCodeSet(previous)
		return stop
	}
	if ir.OpcodeHostAbiStandardInputCheckFof(op) {
		// A prompt printed before the read reaches the terminal first.
		if len(machine.CxIrVirtualMachineOutput) > 0 {
			machine.cxIrVirtualMachineResumeProgramCounter = machine.CxIrVirtualMachineProgramCounter
			return CxIrRunStopCodeOutputFlush
		}
		previous := machine.CxIrVirtualMachineRunState.CxRunStateCodeSet(runstate.CxRunStateCodeInputWait)
		stop := machine.hostAbiCommandRun(reference, op, in.CxIrInstructionN, offset, code)
		machine.CxIrVirtualMachineRunState.CxRunStateCodeSet(previous)
		return stop
	}
	if op == ir.OpcodeHostAbiLlmDecodeReadDecodedTokens {
		return machine.decodeTokensReadRun(reference, code[machine.cxIrVirtualMachineResumeProgramCounter:machine.cxIrVirtualMachineResumeProgramCounter+in.CxIrInstructionN])
	}
	if op == ir.OpcodeHostAbiClockMonotonicWaitNanoseconds {
		return machine.clockWaitRun(reference, in, code[machine.cxIrVirtualMachineResumeProgramCounter:machine.cxIrVirtualMachineResumeProgramCounter+in.CxIrInstructionN])
	}
	if in.CxIrInstructionM != 0 {
		return machine.randomNumberGenerate(reference, in)
	}
	return machine.hostAbiCommandRun(reference, op, in.CxIrInstructionN, offset, code)
}

// hostAbiCommandRun runs the command of op with operandCount operands in code after it, or with
// the block at offset for a command with bytes.
func (machine *CxIrVirtualMachine) hostAbiCommandRun(reference *cxabi.CxAbiCxIrRunHostReference, op ir.CxIrOpcode, operandCount uint32, offset uint32, code []ir.CxIrInstruction) CxIrRunStopCode {
	commandType := ir.OpcodeCxAbiCommandStructTypeCodeFindFof(op)
	if !commandType.CxAbiCommandStructTypeCodeVariableSizeCheckFof() {
		machine.cxIrVirtualMachineResumeProgramCounter += operandCount
		return machine.hostAbiOperandsRun(reference, commandType, code[machine.CxIrVirtualMachineProgramCounter+1:machine.cxIrVirtualMachineResumeProgramCounter])
	}
	if op == ir.OpcodeHostAbiStringCreate {
		return machine.hostAbiStringCreate(reference, offset)
	}
	return machine.hostAbiCommandWithBytesRun(reference, commandType, offset)
}

// hostAbiOperandsRun runs a command of fixed size with operands, its inputs and
// then the outputs the program takes, all i64. CxIrImageCheckFon checked their offsets.
func (machine *CxIrVirtualMachine) hostAbiOperandsRun(reference *cxabi.CxAbiCxIrRunHostReference, commandType cxabi.CxAbiCommandStructTypeCode, operands []ir.CxIrInstruction) CxIrRunStopCode {
	command, _ := reference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateCommandStructReserveFon(commandType, 0)
	return machine.hostAbiCommandOperandsRun(reference, command, operands)
}

// hostAbiCommandOperandsRun runs command, which the caller took.
func (machine *CxIrVirtualMachine) hostAbiCommandOperandsRun(reference *cxabi.CxAbiCxIrRunHostReference, command cxabi.CxAbiCommandStructBytes, operands []ir.CxIrInstruction) CxIrRunStopCode {
	memory := machine.CxIrVirtualMachineMemory
	framePointer := machine.CxIrVirtualMachineFramePointer
	for len(operands) > 0 && operands[0].CxIrInstructionOpcode == ir.OpcodeCallArg {
		in := &operands[0]
		wUI64(command, in.CxIrInstructionC, rUI64(memory, in.CxIrInstructionA+framePointer&-uint32(in.CxIrInstructionMode&ir.CxIrInstructionModeFrameA)))
		operands = operands[1:]
	}
	if !reference.CxAbiCxIrRunHostReferenceCommandStructSendFon(command, memory) {
		return machine.slowStop(CxIrRunStopCodeCxAbiHostCommandOutputFileDifference)
	}
	for i := range operands {
		in := &operands[i]
		wUI64(memory, in.CxIrInstructionC+framePointer&-uint32(in.CxIrInstructionMode&ir.CxIrInstructionModeFrameC>>2), rUI64(command, in.CxIrInstructionA))
	}
	return stopSlow
}

// hostAbiStringCreate runs string_create on the block str, string, error.
func (machine *CxIrVirtualMachine) hostAbiStringCreate(reference *cxabi.CxAbiCxIrRunHostReference, offset uint32) CxIrRunStopCode {
	text, valid := memoryStrRead(machine.CxIrVirtualMachineMemory, offset, machine.cxIrVirtualMachineHeapEnd)
	if !valid {
		return machine.slowStop(CxIrRunStopCodeAddressInvalid)
	}
	outputs := offset + machinePointerSizeBytes
	command, taken := reference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateCommandStructReserveFon(cxabi.CxAbiCommandStructTypeCodeStringCreate, len(text))
	if !taken {
		return machine.hostAbiRefuse(cxabi.CxAbiCommandStructTypeCodeStringCreate, outputs, cxabi.CxAbiCommandStructErrorCodeCommandStructRingFull)
	}
	command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructStringCreateInputStringByteCountOffset, int64(len(text)))
	copy(command[cxabi.CxAbiCommandStructStringCreateInputStringBytesOffset:], text)
	return machine.hostAbiFinish(reference, command, hostAbiBlockFieldSizeBytes, outputs)
}

// hostAbiCommandWithBytesRun runs a command that copies bytes of the program, on the block of
// i64 inputs, the last one the count, the address and size of a ui8 array, outputs, error.
func (machine *CxIrVirtualMachine) hostAbiCommandWithBytesRun(reference *cxabi.CxAbiCxIrRunHostReference, commandType cxabi.CxAbiCommandStructTypeCode, offset uint32) CxIrRunStopCode {
	memory := machine.CxIrVirtualMachineMemory
	bytesOperand := offset + uint32(cxabi.CxAbiCommandStructInputFieldCountTable[commandType.CxAbiCommandStructTypeCodeTableIndexReadFof()])*hostAbiBlockFieldSizeBytes
	address := rPointer(memory, bytesOperand)
	sizeBytes := rPointer(memory, bytesOperand+machinePointerSizeBytes)
	outputs := bytesOperand + 2*machinePointerSizeBytes
	if address > uint64(len(memory)) || sizeBytes > uint64(len(memory))-address {
		return machine.slowStop(CxIrRunStopCodeAddressInvalid)
	}
	count := valuetypes.I64Read(memory, valuetypes.CxMemoryAddress(bytesOperand-hostAbiBlockFieldSizeBytes))
	if count < 0 || uint64(count) > sizeBytes {
		return machine.hostAbiRefuse(commandType, outputs, cxabi.CxAbiCommandStructErrorCodeInputOutOfRange)
	}
	content := memory[address : address+uint64(count)]
	command, taken := reference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateCommandStructReserveFon(commandType, len(content))
	if !taken {
		return machine.hostAbiRefuse(commandType, outputs, cxabi.CxAbiCommandStructErrorCodeCommandStructRingFull)
	}
	copy(command[cxabi.CxAbiCommandStructHeaderSizeBytes:], memory[offset:bytesOperand])
	if commandType.CxAbiCommandStructTypeCodeInputBytesCheckFof() {
		copy(command[cxabi.CxAbiCommandStructFixedSizeBytesTable[commandType.CxAbiCommandStructTypeCodeTableIndexReadFof()]:], content)
	}
	stop := machine.hostAbiFinish(reference, command, bytesOperand-offset, outputs)
	if stop == stopSlow {
		copy(content, command.CxAbiCommandStructOutputBytesReadFof())
	}
	return stop
}

// hostAbiFinish runs command and copies its outputs, the fields after
// inputBytes, and its error to the block at outputs.
func (machine *CxIrVirtualMachine) hostAbiFinish(reference *cxabi.CxAbiCxIrRunHostReference, command cxabi.CxAbiCommandStructBytes, inputBytes uint32, outputs uint32) CxIrRunStopCode {
	if !reference.CxAbiCxIrRunHostReferenceCommandStructSendFon(command, machine.CxIrVirtualMachineMemory) {
		return machine.slowStop(CxIrRunStopCodeCxAbiHostCommandOutputFileDifference)
	}
	fieldsEnd := uint32(cxabi.CxAbiCommandStructFixedSizeBytesTable[command.CxAbiCommandStructTypeCodeReadFof().CxAbiCommandStructTypeCodeTableIndexReadFof()])
	copied := copy(machine.CxIrVirtualMachineMemory[outputs:], command[cxabi.CxAbiCommandStructHeaderSizeBytes+inputBytes:fieldsEnd])
	valuetypes.I64Write(machine.CxIrVirtualMachineMemory, valuetypes.CxMemoryAddress(outputs+uint32(copied)), int64(command.CxAbiCommandStructErrorCodeReadFof()))
	reference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateCommandStructReleaseFon()
	return stopSlow
}

// hostAbiRefuse writes 0 to the outputs of a command that did not run and
// commandError after them.
func (machine *CxIrVirtualMachine) hostAbiRefuse(commandType cxabi.CxAbiCommandStructTypeCode, outputs uint32, commandError cxabi.CxAbiCommandStructErrorCode) CxIrRunStopCode {
	index := commandType.CxAbiCommandStructTypeCodeTableIndexReadFof()
	outputBytes := uint32(cxabi.CxAbiCommandStructFixedSizeBytesTable[index]-cxabi.CxAbiCommandStructHeaderSizeBytes) - uint32(cxabi.CxAbiCommandStructInputFieldCountTable[index])*hostAbiBlockFieldSizeBytes
	clear(machine.CxIrVirtualMachineMemory[outputs : outputs+outputBytes])
	valuetypes.I64Write(machine.CxIrVirtualMachineMemory, valuetypes.CxMemoryAddress(outputs+outputBytes), int64(commandError))
	return stopSlow
}
