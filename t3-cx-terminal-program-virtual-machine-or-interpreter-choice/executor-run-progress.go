package programrun

import (
	"fmt"

	output "github.com/skycoin/skycoin-cx/t0-cx-runtime-program-output-writer"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap and the GC roots. This runs vm or the old
	// loop, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	vm "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program-virtual-machine"
	printer "github.com/skycoin/skycoin-cx/t2-cx-runtime-program-error-printer"
	interpreter "github.com/skycoin/skycoin-cx/t2-cx-runtime-syntax-tree-interpreter"
)

// ExecutorRunProgress is a run of a plan that returns to its caller while the
// program waits for a time, so one goroutine or a browser timer can serve many
// runs. A caller that drops one first ends it with ProgramStopRequest and
// ExecutorRunProgressRunResumeFon.
type ExecutorRunProgress struct {
	executorRunProgressProgram   *ast.CXProgram
	executorRunProgressArguments []string
	// executorRunProgressMachine is nil on the old loop.
	executorRunProgressMachine      *vm.CxIrVirtualMachine
	executorRunProgressWriter       *output.CxIrRunOutputWriter
	executorRunProgressLibrariesEnd func()
	executorRunProgressMainStarted  bool
	executorRunProgressStarted      bool
	executorRunProgressEnded        bool
	executorRunProgressExitCode     int32
}

// ExecutorRunProgressStart prepares the run of plan, which executes nothing
// before the first ExecutorRunProgressRunResumeFon.
func ExecutorRunProgressStart(prgrm *ast.CXProgram, plan *ExecutorRunPlan, cxArgs []string) *ExecutorRunProgress {
	progress := &ExecutorRunProgress{executorRunProgressProgram: prgrm, executorRunProgressArguments: cxArgs}
	switch {
	case plan.ExecutorRunPlanEnded:
		progress.executorRunProgressEnd(plan.ExecutorRunPlanExitCode)
	case plan.ExecutorRunPlanVm:
		progress.executorRunProgressMachine = executorVmMachineMake(prgrm, &plan.ExecutorRunPlanImage, cxArgs)
		progress.executorRunProgressVmPrepare()
	}
	return progress
}

// ExecutorRunProgressRunResumeFon runs the program until it ends or waits for a
// time. It returns the exit code and true at the end. After false the caller
// waits for ExecutorRunProgressWaitNanosecondsRead and calls it again. It waits
// itself for what is left.
func (progress *ExecutorRunProgress) ExecutorRunProgressRunResumeFon() (exitCode int32, ended bool) {
	switch {
	case progress.executorRunProgressEnded:
	case progress.executorRunProgressMachine != nil:
		if code, vmEnded := progress.executorRunProgressVmContinue(); vmEnded {
			progress.executorRunProgressEnd(code)
		}
	default:
		progress.executorRunProgressOldLoopContinue()
	}
	return progress.executorRunProgressExitCode, progress.executorRunProgressEnded
}

// ExecutorRunProgressWaitNanosecondsRead returns how long the program still
// waits, 0 when it can go on.
func (progress *ExecutorRunProgress) ExecutorRunProgressWaitNanosecondsRead() int64 {
	prgrm := progress.executorRunProgressProgram
	if progress.executorRunProgressEnded || prgrm.ProgramRun.CxIrRunHostReference == nil {
		return 0
	}
	return prgrm.ProgramRun.CxIrRunHostReference.CxAbiCxIrRunHostReferenceClockWaitNanosecondsReadFof()
}

// executorRunProgressEnd keeps the exit code and closes what the run opened.
func (progress *ExecutorRunProgress) executorRunProgressEnd(exitCode int32) {
	progress.executorRunProgressEnded, progress.executorRunProgressExitCode = true, exitCode
	if progress.executorRunProgressLibrariesEnd != nil {
		progress.executorRunProgressLibrariesEnd()
	}
	progress.executorRunProgressProgram.ProgramFilesClose()
	executorNetRunStop(progress.executorRunProgressProgram)
}

func (progress *ExecutorRunProgress) executorRunProgressOldLoopContinue() {
	prgrm := progress.executorRunProgressProgram
	prgrm.ProgramRun.CxIrRunTimeWaitReturns = true
	err := interpreter.RunCompiled(prgrm, 0, progress.executorRunProgressArguments)
	prgrm.ProgramRun.CxIrRunTimeWaitReturns = false
	switch {
	case err != nil:
		fmt.Fprintln(prgrm.ProgramStderrWriterOf(), "error:", err) //nolint:errcheck // the run has ended
		progress.executorRunProgressEnd(valuetypes.CXInternalError)
	case prgrm.ProgramRun.CxIrRunExitCalled:
		progress.executorRunProgressEnd(prgrm.ProgramRun.CxIrRunExitCode)
	case prgrm.ProgramRun.CxIrRunStopped:
		progress.executorRunProgressEnd(valuetypes.CXRuntimeStopped)
	case prgrm.ProgramRun.CxIrRunRuntimeError.RuntimeErrorRecordRaised:
		progress.executorRunProgressEnd(int32(printer.RuntimeErrorPrint(prgrm)))
	case prgrm.ProgramRun.CxIrRunTimeWaiting:
	case prgrm.ProgramRun.CxIrRunAssertFailed:
		progress.executorRunProgressEnd(valuetypes.CXAssert)
	default:
		progress.executorRunProgressEnd(valuetypes.CXSuccess)
	}
}
