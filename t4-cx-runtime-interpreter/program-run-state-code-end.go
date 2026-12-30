package interpreter

import (
	"github.com/skycoin/skycoin-cx/t2-cx-core-runstate"
	// GCREACH: t3-cx-core-ast owns the heap and the GC roots. This file reads how a run
	// ended and allocates nothing, see docs/GarbageCollector.md.
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// programRunStateCodeEnd returns what the run of cxprogram does after
// RunCompiled returned with err.
func programRunStateCodeEnd(cxprogram *ast.CXProgram, err error) runstate.CxRunStateCode {
	switch {
	case err != nil:
		return runstate.CxRunStateCodeEndedFault
	case cxprogram.ProgramRun.CxIrRunExitCalled:
		return runstate.CxRunStateCodeEndedExit
	case cxprogram.ProgramRun.CxIrRunStopped:
		return runstate.CxRunStateCodeEndedStopRequest
	case cxprogram.ProgramRun.CxIrRunTimeWaiting:
		return runstate.CxRunStateCodeTimeWait
	case cxprogram.ProgramRun.CxIrRunRuntimeError.RuntimeErrorRecordRaised:
		return cxprogram.RuntimeErrorRunStateCode()
	case cxprogram.ProgramRun.CxIrRunCallStack[0].Function != ast.CXFunctionGidNil:
		return runstate.CxRunStateCodeNextStepsWait
	}
	return runstate.CxRunStateCodeEndedReturn
}
