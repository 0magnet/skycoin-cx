package ast

import (
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
)

// ProgramTimeSleep waits with the command clock-monotonic_nanoseconds-wait, for
// the old opcode time.Sleep. It raises a runtime error when the run has no host.
func (prgrm *CXProgram) ProgramTimeSleep(milliseconds int32) {
	state := prgrm.ProgramCxAbiProgramRunState
	if state == nil {
		RuntimeFaultRaise(prgrm, RuntimeHostMissing{})
		return
	}
	command, taken := state.CxAbiProgramRunStateCommandStructReserveFon(cxabi.CxAbiCommandStructTypeCodeClockMonotonicNanosecondsWait, 0)
	if taken {
		// time.Sleep takes a negative time as 0.
		command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructClockMonotonicNanosecondsWaitWaitNanosecondsOffset, int64(max(0, milliseconds))*int64(time.Millisecond))
	}
	if !taken || !state.CxAbiProgramRunStateCommandStructSendFon(command, prgrm.Memory) {
		RuntimeFaultRaise(prgrm, cxabi.CxAbiHostAnswerFileDifferenceError{})
		return
	}
	state.CxAbiProgramRunStateCommandStructReleaseFon()
	prgrm.ProgramTimeWaitRun()
}
