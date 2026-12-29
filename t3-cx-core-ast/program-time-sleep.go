package ast

import (
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
)

// ProgramTimeSleep waits with the command clock-monotonic_wait-nanoseconds, for
// the old opcode time.ClockMonotonicMillisecondsWaitFon. It raises a runtime error when the run has no host.
func (prgrm *CXProgram) ProgramTimeSleep(milliseconds int32) {
	reference := prgrm.ProgramCxAbiProgramRunHostReference
	if reference == nil {
		RuntimeFaultRaise(prgrm, RuntimeHostMissing{})
		return
	}
	command, taken := reference.CxAbiProgramRunHostReferenceState.CxAbiProgramRunStateCommandStructReserveFon(cxabi.CxAbiCommandStructTypeCodeClockMonotonicWaitNanoseconds, 0)
	if taken {
		// time.ClockMonotonicMillisecondsWaitFon takes a negative time as 0.
		command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructClockMonotonicWaitNanosecondsInputClockMonotonicNanosecondsToWaitOffset, int64(max(0, milliseconds))*int64(time.Millisecond))
	}
	if !taken || !reference.CxAbiProgramRunHostReferenceCommandStructSendFon(command, prgrm.Memory) {
		RuntimeFaultRaise(prgrm, cxabi.CxAbiHostCommandOutputFileDifferenceError{})
		return
	}
	reference.CxAbiProgramRunHostReferenceState.CxAbiProgramRunStateCommandStructReleaseFon()
	prgrm.ProgramTimeWaitRun()
}
