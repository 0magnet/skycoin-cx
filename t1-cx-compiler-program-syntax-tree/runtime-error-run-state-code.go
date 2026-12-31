package ast

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	runstate "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-state-outside-memory"
)

// RuntimeErrorRunStateCode returns which end of a run the runtime error of
// prgrm is.
func (prgrm *CXProgram) RuntimeErrorRunStateCode() runstate.CxRunStateCode {
	if _, difference := prgrm.ProgramRun.CxIrRunRuntimeError.RuntimeErrorRecordPanicValue.(RuntimeReplayDifference); difference {
		return runstate.CxRunStateCodeEndedReplayDifference
	}
	switch prgrm.ProgramRun.CxIrRunRuntimeError.RuntimeErrorRecordCode {
	case valuetypes.CXAssert:
		return runstate.CxRunStateCodeEndedAssert
	case valuetypes.CXRuntimeStepLimit:
		return runstate.CxRunStateCodeEndedLimit
	case valuetypes.CXRuntimeNotImplemented, valuetypes.CXRuntimeLibraryDisabled:
		return runstate.CxRunStateCodeEndedOpcodeRefused
	}
	return runstate.CxRunStateCodeEndedFault
}
