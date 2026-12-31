package programrun

import (
	"fmt"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	runstate "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-state-outside-memory"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap and the GC roots. ExecutorRun runs vm, whose collector
	// it gives the roots of the old loop, or the old loop, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	compileropcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-compiler-opcodes"
	minimumpackages "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-registration-of-minimum-packages"
	printer "github.com/skycoin/skycoin-cx/t2-cx-runtime-program-error-printer"
	interpreter "github.com/skycoin/skycoin-cx/t2-cx-runtime-syntax-tree-interpreter"
)

// ExecutorRunPlan is a program ExecutorRunPlanBuild made ready to run, and
// ExecutorRunPlanRun runs it. ExecutorRunPlanEnded is a program that ended
// before it ran, with ExecutorRunPlanExitCode. ExecutorRunPlanVm runs
// ExecutorRunPlanImage on vm, and otherwise the program runs on the old
// loop.
type ExecutorRunPlan struct {
	ExecutorRunPlanImage    ir.CxIrImage
	ExecutorRunPlanVm       bool
	ExecutorRunPlanEnded    bool
	ExecutorRunPlanExitCode int32
}

// ExecutorRunPlanBuild does the part of ExecutorRun before the run: it
// resolves the libraries, lowers prgrm and gives the libraries their tables.
// It writes the state the libraries share in the process, so a host that
// runs several programs at once builds one plan at a time.
func ExecutorRunPlanBuild(prgrm *ast.CXProgram, executor ast.CompileTargetExecutorName) ExecutorRunPlan {
	minimumpackages.LibrariesEnabledResolve(prgrm)
	if code := minimumpackages.OperationRefused(prgrm); code != 0 {
		fmt.Fprintln(prgrm.ProgramStdoutWriterOf(), minimumpackages.OperationRefusalLine(prgrm, code))
		prgrm.ProgramRun.CxIrRunState.CxRunStateCodeSet(runstate.CxRunStateCodeEndedOpcodeRefused)
		return ExecutorRunPlan{ExecutorRunPlanEnded: true, ExecutorRunPlanExitCode: valuetypes.CXRuntimeLibraryDisabled}
	}
	if minimumpackages.LibrariesActive(prgrm)[opcodetable.LibraryCodeNet] {
		if err := executorNetRunStart(prgrm); err != nil {
			fmt.Fprintf(prgrm.ProgramStderrWriterOf(), "library %s: %s\n", opcodetable.LibraryNameOf(opcodetable.LibraryCodeNet), err)
			prgrm.ProgramRun.CxIrRunState.CxRunStateCodeSet(runstate.CxRunStateCodeEndedFault)
			return ExecutorRunPlan{ExecutorRunPlanEnded: true, ExecutorRunPlanExitCode: valuetypes.CXInternalError}
		}
	}
	minimumpackages.CxAbiCxIrRunStateStartFon(prgrm)
	prgrm.CXProgramCompileEndFon()
	if minimumpackages.LibrariesActive(prgrm)[opcodetable.LibraryCodeCompiler] {
		// vm passes its type table and image store to every call (D152).
		compileropcodes.LibraryPrepare(prgrm, &prgrm.ProgramOperationsEnabled, prgrm.ProgramOutputMode, nil, nil)
	}

	if executor != ExecutorOld {
		image, _, outside := ExecutorLowerWithOldLoopOperators(prgrm)
		switch {
		case outside == "":
			// An operator OpcodeOldLoopOperatorRun runs, and a callback it
			// makes, take the operand buffers of the old loop.
			prgrm.RunBuffersPrepare()
			return ExecutorRunPlan{ExecutorRunPlanImage: image, ExecutorRunPlanVm: true}
		case executor == ExecutorVm:
			fmt.Fprintf(prgrm.ProgramStderrWriterOf(), "cannot run on vm: %s\n", outside)
			prgrm.ProgramRun.CxIrRunState.CxRunStateCodeSet(runstate.CxRunStateCodeEndedOpcodeRefused)
			return ExecutorRunPlan{ExecutorRunPlanEnded: true, ExecutorRunPlanExitCode: valuetypes.CXRuntimeNotImplemented}
		}
	}

	LibrariesPrepare(prgrm)
	interpreter.RunPrepare(prgrm)
	return ExecutorRunPlan{}
}

// ExecutorRunPlanRun runs prgrm as plan says and returns the exit code, see
// ExecutorRun. A run that ExecutorRunPlanBuild prepared reads no state of the
// process apart from the system libraries the program calls, and closes the
// sockets and files of prgrm at its end.
func ExecutorRunPlanRun(prgrm *ast.CXProgram, plan *ExecutorRunPlan, cxArgs []string) int32 {
	defer executorNetRunStop(prgrm)
	defer prgrm.ProgramFilesClose()
	switch {
	case plan.ExecutorRunPlanEnded:
		return plan.ExecutorRunPlanExitCode
	case plan.ExecutorRunPlanVm:
		return ExecutorVmRun(prgrm, &plan.ExecutorRunPlanImage, cxArgs)
	}
	if err := interpreter.RunCompiled(prgrm, 0, cxArgs); err != nil {
		fmt.Fprintln(prgrm.ProgramStderrWriterOf(), "error:", err)
		return valuetypes.CXInternalError
	}
	if prgrm.ProgramRun.CxIrRunExitCalled {
		return prgrm.ProgramRun.CxIrRunExitCode
	}
	if prgrm.ProgramRun.CxIrRunStopped {
		return valuetypes.CXRuntimeStopped
	}
	if prgrm.ProgramRun.CxIrRunRuntimeError.RuntimeErrorRecordRaised {
		return int32(printer.RuntimeErrorPrint(prgrm))
	}
	if prgrm.ProgramRun.CxIrRunAssertFailed {
		return valuetypes.CXAssert
	}
	return valuetypes.CXSuccess
}
