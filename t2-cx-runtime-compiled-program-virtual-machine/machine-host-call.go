package vm

import (
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
)

// The host opcodes and the program arguments, see docs/IR.md "Host calls".

// timeRead runs OpcodeTimeUnixNano and OpcodeTimeUnixMilli with the wall clock
// command of the host ABI, as OpTimeClockWallReadNanosecondsSince1970 and OpTimeClockWallReadMillisecondsSince1970 do.
func (machine *CxIrVirtualMachine) timeRead(op ir.CxIrOpcode, c uint32) CxIrRunStopCode {
	reference := machine.CxIrVirtualMachineClockCxAbiCxIrRunHostReference
	if reference == nil {
		return machine.slowStop(CxIrRunStopCodeOpcodeInvalid)
	}
	command, taken := reference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateCommandStructReserveFon(cxabi.CxAbiCommandStructTypeCodeClockWallReadNanoseconds, 0)
	if !taken || !reference.CxAbiCxIrRunHostReferenceCommandStructSendFon(command, machine.CxIrVirtualMachineMemory) {
		return machine.slowStop(CxIrRunStopCodeCxAbiHostCommandOutputFileDifference)
	}
	now := command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructClockWallReadNanosecondsOutputClockWallNanosecondsSince1970UtcOffset)
	reference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateCommandStructReleaseFon()
	if op == ir.OpcodeTimeUnixMilli {
		now /= int64(time.Millisecond)
	}
	wI64(machine.CxIrVirtualMachineMemory, c, now)
	return stopSlow
}

// ArgumentsWrite gives os.Args at CxIrVirtualMachineArgumentsAddress the
// CxIrVirtualMachineArguments, as osArgsWrite of the old loop does after *init and
// before main: a new str for each argument appended to a slice that starts
// nil. A program without os.Args has the address 0 and gets nothing.
func (machine *CxIrVirtualMachine) ArgumentsWrite() CxIrRunStopCode {
	if machine.CxIrVirtualMachineArgumentsAddress == 0 {
		return CxIrRunStopCodeReturn
	}
	var slice uint32
	var element [8]byte
	for _, argument := range machine.CxIrVirtualMachineArguments {
		heapObjectAddress, stop := machine.strAllocate(argument)
		if stop != stopSlow {
			return stop
		}
		wPointer(element[:], 0, heapObjectAddress)
		if slice, stop = machine.sliceAppendBytes(uint64(slice), machinePointerSizeBytes, 1, element[:machinePointerSizeBytes]); stop != stopSlow {
			return stop
		}
	}
	wPointer(machine.CxIrVirtualMachineMemory, machine.CxIrVirtualMachineArgumentsAddress, slice)
	return CxIrRunStopCodeReturn
}

// osprocRun runs OpcodeOsprocRun on the block at offset, the inputs command
// str, maxSize i32, timeoutMs i32 and dir str, then the outputs runError
// i32, exitCode i32 and output str, as OpOsprocCommandExecuteWithJoinedOutput.
func (machine *CxIrVirtualMachine) osprocRun(offset uint32) CxIrRunStopCode {
	if machine.CxIrVirtualMachineProgramRun == nil {
		return machine.slowStop(CxIrRunStopCodeOpcodeInvalid)
	}
	mem := machine.CxIrVirtualMachineMemory
	pointer := machinePointerSizeBytes
	command, valid := memoryStrRead(mem, offset, machine.cxIrVirtualMachineHeapEnd)
	if !valid {
		return machine.slowStop(CxIrRunStopCodeAddressInvalid)
	}
	directory, valid := memoryStrRead(mem, offset+pointer+8, machine.cxIrVirtualMachineHeapEnd)
	if !valid {
		return machine.slowStop(CxIrRunStopCodeAddressInvalid)
	}
	runError, exitCode, output := machine.CxIrVirtualMachineProgramRun(command, rI32(mem, offset+pointer), rI32(mem, offset+pointer+4), directory)
	outputs := offset + 2*pointer + 8
	wI32(mem, outputs, runError)
	wI32(mem, outputs+4, exitCode)
	heapObjectAddress, stop := machine.strAllocate(output)
	if stop != stopSlow {
		return stop
	}
	wPointer(mem, outputs+8, heapObjectAddress)
	return stopSlow
}
