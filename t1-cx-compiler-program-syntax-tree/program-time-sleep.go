package ast

import (
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
)

// ProgramTimeSleep waits with the command clock-monotonic_wait-nanoseconds, for
// the old opcode time.ClockMonotonicWaitMilliseconds. It raises a runtime error when the run has no host.
func (prgrm *CXProgram) ProgramTimeSleep(milliseconds int32) {
	reference := prgrm.ProgramRun.CxIrRunHostReference
	if reference == nil {
		RuntimeFaultRaise(prgrm, RuntimeHostMissing{})
		return
	}
	command, taken := reference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateCommandStructReserveFon(cxabi.CxAbiCommandStructTypeCodeClockMonotonicWaitNanoseconds, 0)
	if taken {
		// time.ClockMonotonicWaitMilliseconds takes a negative time as 0.
		command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructClockMonotonicWaitNanosecondsInputClockMonotonicNanosecondsToWaitOffset, int64(max(0, milliseconds))*int64(time.Millisecond))
	}
	if !taken || !reference.CxAbiCxIrRunHostReferenceCommandStructSendFon(command, prgrm.Memory) {
		RuntimeFaultRaise(prgrm, cxabi.CxAbiHostCommandOutputFileDifferenceError{})
		return
	}
	reference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateCommandStructReleaseFon()
	prgrm.ProgramTimeWaitRun()
}
