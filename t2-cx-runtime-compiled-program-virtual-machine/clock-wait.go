package vm

import (
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	runstate "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-state-outside-memory"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
)

// timeSleepRun runs the wait command for time.ClockMonotonicWaitMilliseconds, with its i32 milliseconds
// at A. A negative time is 0, as on the old loop.
func (machine *CxIrVirtualMachine) timeSleepRun(reference *cxabi.CxAbiCxIrRunHostReference, in *ir.CxIrInstruction) CxIrRunStopCode {
	milliseconds := rI32(machine.CxIrVirtualMachineMemory, in.CxIrInstructionA+machine.CxIrVirtualMachineFramePointer&-uint32(in.CxIrInstructionMode&ir.CxIrInstructionModeFrameA))
	command, _ := reference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateCommandStructReserveFon(cxabi.CxAbiCommandStructTypeCodeClockMonotonicWaitNanoseconds, 0)
	command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructClockMonotonicWaitNanosecondsInputClockMonotonicNanosecondsToWaitOffset, int64(max(0, milliseconds))*int64(time.Millisecond))
	if !reference.CxAbiCxIrRunHostReferenceCommandStructSendFon(command, machine.CxIrVirtualMachineMemory) {
		return machine.slowStop(CxIrRunStopCodeCxAbiHostCommandOutputFileDifference)
	}
	return machine.clockWaitStop(reference)
}

// clockWaitRun runs the wait command, with its operands after it, and stops
// with CxIrRunStopCodeTimeWait while the host still waits. A replay goes on at once.
func (machine *CxIrVirtualMachine) clockWaitRun(reference *cxabi.CxAbiCxIrRunHostReference, in *ir.CxIrInstruction, operands []ir.CxIrInstruction) CxIrRunStopCode {
	if in.CxIrInstructionM != 0 {
		return machine.timeSleepRun(reference, in)
	}
	machine.cxIrVirtualMachineResumeProgramCounter += in.CxIrInstructionN
	if stop := machine.hostAbiOperandsRun(reference, cxabi.CxAbiCommandStructTypeCodeClockMonotonicWaitNanoseconds, operands); stop != stopSlow {
		return stop
	}
	return machine.clockWaitStop(reference)
}

// clockWaitStop returns CxIrRunStopCodeTimeWait at the next instruction when the last
// command started a wait.
func (machine *CxIrVirtualMachine) clockWaitStop(reference *cxabi.CxAbiCxIrRunHostReference) CxIrRunStopCode {
	if reference.CxAbiCxIrRunHostReferenceClockWaitNanosecondsReadFof() == 0 {
		return stopSlow
	}
	machine.cxIrVirtualMachineTimeWaiting = true
	return CxIrRunStopCodeTimeWait
}

// clockWaitFinish waits for the rest of the wait after CxIrRunStopCodeTimeWait. It
// returns false when the host stopped the run.
func (machine *CxIrVirtualMachine) clockWaitFinish() bool {
	machine.cxIrVirtualMachineTimeWaiting = false
	machine.CxIrVirtualMachineRunState.CxRunStateCodeSet(runstate.CxRunStateCodeTimeWait)
	machine.CxIrVirtualMachineCxAbiCxIrRunHostReference.CxAbiCxIrRunHostReferenceClockWaitBlockFon()
	return !machine.CxIrVirtualMachineStopRequested.Load()
}

// CxIrVirtualMachineTimeWaitNanosecondsReadFof returns the rest of the wait after
// CxIrRunStopCodeTimeWait, 0 when it is over.
func (machine *CxIrVirtualMachine) CxIrVirtualMachineTimeWaitNanosecondsReadFof() int64 {
	if !machine.cxIrVirtualMachineTimeWaiting {
		return 0
	}
	return machine.CxIrVirtualMachineCxAbiCxIrRunHostReference.CxAbiCxIrRunHostReferenceClockWaitNanosecondsReadFof()
}
