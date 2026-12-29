package vm

import (
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
	"github.com/skycoin/skycoin-cx/t2-cx-core-runstate"
	"github.com/skycoin/skycoin-cx/t2-cx-runtime-ir"
)

// timeSleepRun runs the wait command for time.ClockMonotonicMillisecondsWaitFon, with its i32 milliseconds
// at A. A negative time is 0, as on the old loop.
func (machine *Machine) timeSleepRun(reference *cxabi.CxAbiProgramRunHostReference, in *ir.Instr) Stop {
	milliseconds := rI32(machine.MachineMemory, in.InstrA+machine.MachineFramePointer&-uint32(in.InstrMode&ir.InstrModeFrameA))
	command, _ := reference.CxAbiProgramRunHostReferenceState.CxAbiProgramRunStateCommandStructReserveFon(cxabi.CxAbiCommandStructTypeCodeClockMonotonicWaitNanoseconds, 0)
	command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructClockMonotonicWaitNanosecondsInputClockMonotonicNanosecondsToWaitOffset, int64(max(0, milliseconds))*int64(time.Millisecond))
	if !reference.CxAbiProgramRunHostReferenceCommandStructSendFon(command, machine.MachineMemory) {
		return machine.slowStop(StopCxAbiHostCommandOutputFileDifference)
	}
	return machine.clockWaitStop(reference)
}

// clockWaitRun runs the wait command, with its operands after it, and stops
// with StopTimeWait while the host still waits. A replay goes on at once.
func (machine *Machine) clockWaitRun(reference *cxabi.CxAbiProgramRunHostReference, in *ir.Instr, operands []ir.Instr) Stop {
	if in.InstrM != 0 {
		return machine.timeSleepRun(reference, in)
	}
	machine.machineResumePc += in.InstrN
	if stop := machine.hostAbiOperandsRun(reference, cxabi.CxAbiCommandStructTypeCodeClockMonotonicWaitNanoseconds, operands); stop != stopSlow {
		return stop
	}
	return machine.clockWaitStop(reference)
}

// clockWaitStop returns StopTimeWait at the next instruction when the last
// command started a wait.
func (machine *Machine) clockWaitStop(reference *cxabi.CxAbiProgramRunHostReference) Stop {
	if reference.CxAbiProgramRunHostReferenceClockWaitNanosecondsReadFof() == 0 {
		return stopSlow
	}
	machine.machineTimeWaiting = true
	return StopTimeWait
}

// clockWaitFinish waits for the rest of the wait after StopTimeWait. It
// returns false when the host stopped the run.
func (machine *Machine) clockWaitFinish() bool {
	machine.machineTimeWaiting = false
	machine.MachineRunState.CxRunStateCodeSet(runstate.CxRunStateCodeTimeWait)
	machine.MachineCxAbiProgramRunHostReference.CxAbiProgramRunHostReferenceClockWaitBlockFon()
	return !machine.MachineStopRequested.Load()
}

// MachineTimeWaitNanosecondsRead returns the rest of the wait after
// StopTimeWait, 0 when it is over.
func (machine *Machine) MachineTimeWaitNanosecondsRead() int64 {
	if !machine.machineTimeWaiting {
		return 0
	}
	return machine.MachineCxAbiProgramRunHostReference.CxAbiProgramRunHostReferenceClockWaitNanosecondsReadFof()
}
