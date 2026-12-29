package vm

import (
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
	"github.com/skycoin/skycoin-cx/t2-cx-core-runstate"
	"github.com/skycoin/skycoin-cx/t2-cx-runtime-ir"
)

// hostAbiBlockFieldSizeBytes is the size of an i64 of the block at sp.
const hostAbiBlockFieldSizeBytes = uint32(cxabi.CxAbiCommandStructFieldSizeBytes)

// hostAbiOpcodeRun runs the command or clock opcode at MachinePc. A command of
// fixed size has its operands after it, and one with bytes uses the block at sp.
// A machine without a host, as the one of sys/cxir, does not run it.
func (machine *Machine) hostAbiOpcodeRun() Stop {
	code := machine.MachineImage.ImageFuncs[machine.MachineFunction].FuncCode
	in := &code[machine.MachinePc]
	op, offset := in.InstrOpcode, machine.MachineStackPointer
	machine.machineResumePc = machine.MachinePc + 1
	if ir.OpcodeClock(op) {
		return machine.timeRead(op, in.InstrC+machine.MachineFramePointer&-uint32(in.InstrMode&ir.InstrModeFrameC>>2))
	}
	reference := machine.MachineCxAbiProgramRunHostReference
	if reference == nil {
		return machine.slowStop(StopOpcodeInvalid)
	}
	if op >= ir.OpcodeHostAbiOsFileOpenWithReadAccess && op <= ir.OpcodeHostAbiOsFileRemove {
		if machine.fileLogOutputFlushNeeded() {
			machine.machineResumePc = machine.MachinePc
			return StopOutputFlush
		}
		machine.machineResumePc += in.InstrN
		previous := machine.MachineRunState.CxRunStateCodeSet(runstate.CxRunStateCodeHostCommandExecute)
		stop := machine.hostAbiOperandsRun(reference, ir.OpcodeCxAbiCommandStructTypeCodeFindFof(op), code[machine.MachinePc+1:machine.machineResumePc])
		machine.MachineRunState.CxRunStateCodeSet(previous)
		return stop
	}
	if op == ir.OpcodeHostAbiLlmDecodeReadDecodedTokens {
		return machine.decodeTokensReadRun(reference, code[machine.machineResumePc:machine.machineResumePc+in.InstrN])
	}
	if op == ir.OpcodeHostAbiClockMonotonicWaitNanoseconds {
		return machine.clockWaitRun(reference, in, code[machine.machineResumePc:machine.machineResumePc+in.InstrN])
	}
	if in.InstrM != 0 {
		return machine.randomNumberGenerate(reference, in)
	}
	commandType := ir.OpcodeCxAbiCommandStructTypeCodeFindFof(op)
	if !commandType.CxAbiCommandStructTypeCodeVariableSizeCheckFof() {
		machine.machineResumePc += in.InstrN
		return machine.hostAbiOperandsRun(reference, commandType, code[machine.MachinePc+1:machine.machineResumePc])
	}
	if op == ir.OpcodeHostAbiStringCreate {
		return machine.hostAbiStringCreate(reference, offset)
	}
	return machine.hostAbiBufferBytes(reference, commandType, offset)
}

// hostAbiOperandsRun runs a command of fixed size with operands, its inputs and
// then the outputs the program takes, all i64. ImageCheck checked their offsets.
func (machine *Machine) hostAbiOperandsRun(reference *cxabi.CxAbiProgramRunHostReference, commandType cxabi.CxAbiCommandStructTypeCode, operands []ir.Instr) Stop {
	command, _ := reference.CxAbiProgramRunHostReferenceState.CxAbiProgramRunStateCommandStructReserveFon(commandType, 0)
	return machine.hostAbiCommandOperandsRun(reference, command, operands)
}

// hostAbiCommandOperandsRun runs command, which the caller took.
func (machine *Machine) hostAbiCommandOperandsRun(reference *cxabi.CxAbiProgramRunHostReference, command cxabi.CxAbiCommandStructBytes, operands []ir.Instr) Stop {
	memory := machine.MachineMemory
	framePointer := machine.MachineFramePointer
	for len(operands) > 0 && operands[0].InstrOpcode == ir.OpcodeCallArg {
		in := &operands[0]
		wUI64(command, in.InstrC, rUI64(memory, in.InstrA+framePointer&-uint32(in.InstrMode&ir.InstrModeFrameA)))
		operands = operands[1:]
	}
	if !reference.CxAbiProgramRunHostReferenceCommandStructSendFon(command, memory) {
		return machine.slowStop(StopCxAbiHostCommandOutputFileDifference)
	}
	for i := range operands {
		in := &operands[i]
		wUI64(memory, in.InstrC+framePointer&-uint32(in.InstrMode&ir.InstrModeFrameC>>2), rUI64(command, in.InstrA))
	}
	return stopSlow
}

// hostAbiStringCreate runs string_create on the block str, string, error.
func (machine *Machine) hostAbiStringCreate(reference *cxabi.CxAbiProgramRunHostReference, offset uint32) Stop {
	text, valid := memoryStrRead(machine.MachineMemory, offset, machine.machineHeapEnd)
	if !valid {
		return machine.slowStop(StopAddressInvalid)
	}
	outputs := offset + machinePointerSizeBytes
	command, taken := reference.CxAbiProgramRunHostReferenceState.CxAbiProgramRunStateCommandStructReserveFon(cxabi.CxAbiCommandStructTypeCodeStringCreate, len(text))
	if !taken {
		return machine.hostAbiRefuse(cxabi.CxAbiCommandStructTypeCodeStringCreate, outputs, cxabi.CxAbiCommandStructErrorCodeCommandStructRingFull)
	}
	command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructStringCreateInputStringByteCountOffset, int64(len(text)))
	copy(command[cxabi.CxAbiCommandStructStringCreateInputStringBytesOffset:], text)
	return machine.hostAbiFinish(reference, command, hostAbiBlockFieldSizeBytes, outputs)
}

// hostAbiBufferBytes runs a command between a byte buffer and the struct on the block
// buffer, start, count, the address and size of a ui8 array, error.
func (machine *Machine) hostAbiBufferBytes(reference *cxabi.CxAbiProgramRunHostReference, commandType cxabi.CxAbiCommandStructTypeCode, offset uint32) Stop {
	memory := machine.MachineMemory
	bytesOperand := offset + 3*hostAbiBlockFieldSizeBytes
	address := rPointer(memory, bytesOperand)
	sizeBytes := rPointer(memory, bytesOperand+machinePointerSizeBytes)
	outputs := bytesOperand + 2*machinePointerSizeBytes
	if address > uint64(len(memory)) || sizeBytes > uint64(len(memory))-address {
		return machine.slowStop(StopAddressInvalid)
	}
	count := valuetypes.I64Read(memory, valuetypes.Pointer(offset+2*hostAbiBlockFieldSizeBytes))
	if count < 0 || uint64(count) > sizeBytes {
		return machine.hostAbiRefuse(commandType, outputs, cxabi.CxAbiCommandStructErrorCodeInputOutOfRange)
	}
	content := memory[address : address+uint64(count)]
	command, taken := reference.CxAbiProgramRunHostReferenceState.CxAbiProgramRunStateCommandStructReserveFon(commandType, len(content))
	if !taken {
		return machine.hostAbiRefuse(commandType, outputs, cxabi.CxAbiCommandStructErrorCodeCommandStructRingFull)
	}
	copy(command[cxabi.CxAbiCommandStructHeaderSizeBytes:], memory[offset:bytesOperand])
	if commandType == cxabi.CxAbiCommandStructTypeCodeByteBufferWriteBytesFromCommandStruct {
		copy(command[cxabi.CxAbiCommandStructByteBufferWriteBytesFromCommandStructInputByteBufferBytesToWriteOffset:], content)
	}
	stop := machine.hostAbiFinish(reference, command, bytesOperand-offset, outputs)
	if stop == stopSlow && commandType == cxabi.CxAbiCommandStructTypeCodeByteBufferReadBytesToCommandStruct && command.CxAbiCommandStructErrorCodeReadFof() == cxabi.CxAbiCommandStructErrorCodeNone {
		copy(content, command[cxabi.CxAbiCommandStructByteBufferReadBytesToCommandStructOutputByteBufferBytesReadOffset:])
	}
	return stop
}

// hostAbiFinish runs command and copies its outputs, the fields after
// inputBytes, and its error to the block at outputs.
func (machine *Machine) hostAbiFinish(reference *cxabi.CxAbiProgramRunHostReference, command cxabi.CxAbiCommandStructBytes, inputBytes uint32, outputs uint32) Stop {
	if !reference.CxAbiProgramRunHostReferenceCommandStructSendFon(command, machine.MachineMemory) {
		return machine.slowStop(StopCxAbiHostCommandOutputFileDifference)
	}
	fieldsEnd := uint32(cxabi.CxAbiCommandStructFixedSizeBytesTable[command.CxAbiCommandStructTypeCodeReadFof().CxAbiCommandStructTypeCodeTableIndexReadFof()])
	copied := copy(machine.MachineMemory[outputs:], command[cxabi.CxAbiCommandStructHeaderSizeBytes+inputBytes:fieldsEnd])
	valuetypes.I64Write(machine.MachineMemory, valuetypes.Pointer(outputs+uint32(copied)), int64(command.CxAbiCommandStructErrorCodeReadFof()))
	reference.CxAbiProgramRunHostReferenceState.CxAbiProgramRunStateCommandStructReleaseFon()
	return stopSlow
}

// hostAbiRefuse writes 0 to the outputs of a command that did not run and
// commandError after them.
func (machine *Machine) hostAbiRefuse(commandType cxabi.CxAbiCommandStructTypeCode, outputs uint32, commandError cxabi.CxAbiCommandStructErrorCode) Stop {
	index := commandType.CxAbiCommandStructTypeCodeTableIndexReadFof()
	outputBytes := uint32(cxabi.CxAbiCommandStructFixedSizeBytesTable[index]-cxabi.CxAbiCommandStructHeaderSizeBytes) - uint32(cxabi.CxAbiCommandStructInputFieldCountTable[index])*hostAbiBlockFieldSizeBytes
	clear(machine.MachineMemory[outputs : outputs+outputBytes])
	valuetypes.I64Write(machine.MachineMemory, valuetypes.Pointer(outputs+outputBytes), int64(commandError))
	return stopSlow
}
