package ast

import runstate "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-state-outside-memory"

// ProgramTimeWaitRun waits for the time that the last clock command named. A
// caller that set CxIrRunTimeWaitReturns gets the run back in place of it.
func (prgrm *CXProgram) ProgramTimeWaitRun() {
	reference := prgrm.ProgramRun.CxIrRunHostReference
	if reference == nil || prgrm.RuntimeFaultRaised() || reference.CxAbiCxIrRunHostReferenceClockWaitNanosecondsReadFof() == 0 {
		return
	}
	if prgrm.ProgramRun.CxIrRunTimeWaitReturns && prgrm.ProgramRun.CxIrRunCallbackDepth == 0 {
		prgrm.ProgramRun.CxIrRunTimeWaiting = true
		prgrm.ProgramRun.CxIrRunHalted = true
		return
	}
	prgrm.ProgramRun.CxIrRunState.CxRunStateCodeSet(runstate.CxRunStateCodeTimeWait)
	reference.CxAbiCxIrRunHostReferenceClockWaitBlockFon()
	// The command is done, so its opcode does not go back to host-command-execute.
	prgrm.ProgramRun.CxIrRunState.CxRunStateCodeSet(runstate.CxRunStateCodeInstructionsExecute)
}
