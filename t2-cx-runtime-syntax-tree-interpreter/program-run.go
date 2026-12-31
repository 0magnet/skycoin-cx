package interpreter

import (
	"errors"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	runstate "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-state-outside-memory"
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap and the GC roots. The old loop runs opcodes that
	// allocate, which adds to the GC pressure, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// RunCxAst runs cxprogram. A runtime error ends the run with nil and is left
// in cxprogram.RuntimeError for the printer package, see #413.
func RunCxAst(cxprogram *ast.CXProgram, untilEnd bool, maxOps int, untilCall valuetypes.CxMemoryAddress) error {
	defer ast.RuntimeError(cxprogram)
	return runLoop(cxprogram, untilEnd, maxOps, untilCall, &cxprogram.ProgramRun.CxIrRunInputValues, &cxprogram.ProgramRun.CxIrRunOutputValues)
}

// runLoop is RunCxAst without the deferred RuntimeError. A panic goes up to
// the RunCxAst that runs the opcode which called Callback. The outer loop
// ticks the GC after each step. The loop Callback nests inside a native
// opcode does not, so nothing moves under that opcode.
// GCREACH: the GC tick, at a safe point where every root is in a slot,
// see docs/GarbageCollector.md.
func runLoop(cxprogram *ast.CXProgram, untilEnd bool, maxOps int, untilCall valuetypes.CxMemoryAddress, inputs *[]ast.CXValue, outputs *[]ast.CXValue) error {
	var opCount int = 0
	gcTick := !untilCall.CxMemoryAddressValidCheckFof()
	// fn is borrowed for the run, which removes no
	// function, and is read again only when the call names another function.
	var fn *ast.CXFunction
	fnGid := ast.CXFunctionGidNil
	// Only a frame set up before the loop can pass the stack, as callPush
	// checks every push in it, so the stack is checked once here (#417).
	if !cxprogram.ProgramRun.CxIrRunHalted && (untilEnd || maxOps > 0) && (!untilCall.CxMemoryAddressValidCheckFof() || cxprogram.ProgramRun.CxIrRunCallStackTop > untilCall) &&
		cxprogram.Stack.Pointer > cxprogram.ProgramStackSizeOf() {
		ast.RuntimeFaultStackOverflowRaise(cxprogram)
		return nil
	}
	for !cxprogram.ProgramRun.CxIrRunHalted && !cxprogram.ProgramStopCheck() && (untilEnd || (opCount < maxOps)) && (!untilCall.CxMemoryAddressValidCheckFof() || cxprogram.ProgramRun.CxIrRunCallStackTop > untilCall) {
		call := &cxprogram.ProgramRun.CxIrRunCallStack[cxprogram.ProgramRun.CxIrRunCallStackTop]
		if call.Function != fnGid {
			fnGid = call.Function
			fn = cxprogram.CxIrState.CxIrStateCXFunctionFindOrRunEnd(fnGid)
		}

		// A line marker changes no state the loop or the GC tick reads, so a
		// run to the end steps over it. A run of maxOps steps counts it (#417).
		if untilEnd {
			for call.ExpressionIndex < fn.ExpressionCount && fn.Expressions[call.ExpressionIndex].Type == ast.CXOperationTypeLine {
				call.ExpressionIndex++
			}
		}

		opCount++

		err := call.Call(cxprogram, fn, inputs, outputs)
		if err != nil {
			return err
		}
		if cxprogram.RuntimeFaultRaised() {
			return nil
		}
		if gcTick && ast.GarbageCollectorCheck(cxprogram) {
			ast.GarbageCollectorTrigger(cxprogram)
		}
	}

	return nil
}

// sysInitRun runs *init, ticking the GC after each step as runLoop does.
// A runtime error ends it with nil and is left in cxprogram.RuntimeError, as in RunCxAst.
// GCREACH: the GC tick of *init, see docs/GarbageCollector.md.
func sysInitRun(cxprogram *ast.CXProgram, mod *ast.CXPackage) error {
	defer ast.RuntimeError(cxprogram)
	fn, err := mod.FunctionGet(cxprogram, cxprogram.CxIrState.CxIrStateNameSysInit)
	if err != nil {
		return err
	}

	// *init function
	// OBJMODEL: state.CXCallMng.CXCallCreate(), phase 4 #366.
	// Now a constructor call, site S1249.
	mainCall := CallMake(cxprogram, cxprogram.CXProgramFunctionGid(fn))
	cxprogram.ProgramRun.CxIrRunCallStack[0] = mainCall
	cxprogram.Stack.Pointer = fn.FrameSizeBytes

	for !cxprogram.ProgramRun.CxIrRunHalted && !cxprogram.ProgramStopCheck() {
		call := &cxprogram.ProgramRun.CxIrRunCallStack[cxprogram.ProgramRun.CxIrRunCallStackTop]
		err = call.Call(cxprogram, cxprogram.CxIrState.CxIrStateCXFunctionFindOrRunEnd(call.Function), &cxprogram.ProgramRun.CxIrRunInputValues, &cxprogram.ProgramRun.CxIrRunOutputValues)
		if err != nil {
			return err
		}
		if cxprogram.RuntimeFaultRaised() {
			return nil
		}
		if ast.GarbageCollectorCheck(cxprogram) {
			ast.GarbageCollectorTrigger(cxprogram)
		}
	}
	// we reset call state
	cxprogram.ProgramRun.CxIrRunHalted = false
	cxprogram.ProgramRun.CxIrRunCallStackTop = 0
	cxprogram.ProgramRun.CxIrRunCallStack[0].Function = ast.CXFunctionGidNil

	return nil
}

// GCREACH: allocates the os.Args strs and slice, which adds to
// the GC pressure, see docs/GarbageCollector.md.
func osArgsWrite(cxprogram *ast.CXProgram, args []string) error {
	// PackageGet builds an error when os is not imported, so look first.
	if _, imported := cxprogram.Packages[cxprogram.CxIrState.CxIrStateNameOs]; !imported {
		return nil
	}
	if osPkg, err := cxprogram.PackageGet(cxprogram.CxIrState.CxIrStateNameOs); err == nil {
		argsOffset := valuetypes.CxMemoryAddress(0)
		if osGlbl, err := osPkg.GlobalGet(cxprogram, cxprogram.CxIrState.CxIrStateNameOsArgs); err == nil {
			for _, arg := range args {
				argOffset := ast.StrAllocate(cxprogram, valuetypes.StrText(arg))

				var argOffsetBytes [valuetypes.PointerSizeBytes]byte
				valuetypes.PtrWrite(argOffsetBytes[:], 0, argOffset)
				argsOffset = ast.SliceWrite(cxprogram, argsOffset, argOffsetBytes[:])
			}
			valuetypes.PtrWrite(cxprogram.Memory, ast.FinalOffsetGet(cxprogram, 0, nil, osGlbl), argsOffset)
		}
	}
	return nil
}

// RunPrepare sizes the heap and the buffers the old loop reuses, so a run of
// cxprogram allocates no Go memory for them (#407). RunCompiled calls it too,
// and it allocates nothing once cxprogram is prepared.
func RunPrepare(cxprogram *ast.CXProgram) {
	cxprogram.EnsureMinimumHeapSize()
	cxprogram.RunBuffersPrepare()
}

// RunCompiled runs cxprogram from *init and main, or goes on with the call
// in progress, for at most maxOps steps when maxOps is not 0.
func RunCompiled(cxprogram *ast.CXProgram, maxOps int, args []string) error {
	cxprogram.ProgramRun.CxIrRunState.CxRunStateCodeSet(runstate.CxRunStateCodeInstructionsExecute)
	err := runCompiled(cxprogram, maxOps, args)
	cxprogram.ProgramRun.CxIrRunState.CxRunStateCodeSet(programRunStateCodeEnd(cxprogram, err))
	return err
}

func runCompiled(cxprogram *ast.CXProgram, maxOps int, args []string) error {
	if cxprogram.ProgramRun.CxIrRunTimeWaiting {
		timeWaitFinish(cxprogram)
	}
	if code := cxprogram.CXProgramOperationRefused(); code != 0 {
		return errors.New(string(cxprogram.CXProgramOperationRefusalLine(code)))
	}
	RunPrepare(cxprogram)

	var untilEnd bool
	if maxOps == 0 {
		untilEnd = true
	}

	// initializing program resources
	// cxprogram.Stacks = append(cxprogram.Stacks, MakeStack(1024))

	if cxprogram.ProgramRun.CxIrRunCallStack[0].Function == ast.CXFunctionGidNil {
		mod, err := cxprogram.PackageGet(cxprogram.CxIrState.CxIrStateNameMain)
		if err != nil {
			return err
		}

		// then the program is just starting and we need to run the SysInitFunction
		// A run cannot go on in the middle of *init, so a wait there stays in place.
		timeWaitReturns := cxprogram.ProgramRun.CxIrRunTimeWaitReturns
		cxprogram.ProgramRun.CxIrRunTimeWaitReturns = false
		err = sysInitRun(cxprogram, mod)
		cxprogram.ProgramRun.CxIrRunTimeWaitReturns = timeWaitReturns
		if err != nil {
			return err
		}
		if cxprogram.ProgramRun.CxIrRunRuntimeError.RuntimeErrorRecordRaised || cxprogram.ProgramRun.CxIrRunExitCalled || cxprogram.ProgramRun.CxIrRunStopped {
			return nil
		}

		fn, err := mod.FunctionGet(cxprogram, cxprogram.CxIrState.CxIrStateNameMain)
		if err != nil {
			return err
		}

		if len(fn.Expressions) < 1 {
			return nil
		}

		// main function
		// OBJMODEL: state.CXCallMng.CXCallCreate(), phase 4 #366.
		// Now a constructor call, site S1250.
		mainCall := CallMake(cxprogram, cxprogram.CXProgramFunctionGid(fn))
		mainCall.FramePointer = cxprogram.Stack.Pointer
		// initializing program resources
		cxprogram.ProgramRun.CxIrRunCallStack[0] = mainCall

		// cxprogram.Stacks = append(cxprogram.Stacks, MakeStack(1024))
		cxprogram.Stack.Pointer += fn.FrameSizeBytes

		// feeding os.Args
		err = osArgsWrite(cxprogram, args)
		if err != nil {
			return err
		}

		cxprogram.ProgramRun.CxIrRunHalted = false
	}

	if err := RunCxAst(cxprogram, untilEnd, maxOps, valuetypes.InvalidPointer); err != nil {
		return err
	}
	if cxprogram.ProgramRun.CxIrRunRuntimeError.RuntimeErrorRecordRaised {
		return nil
	}

	if cxprogram.ProgramRun.CxIrRunTimeWaiting {
		cxprogram.ProgramRun.CxIrRunHalted = false
		return nil
	}

	if cxprogram.ProgramRun.CxIrRunHalted {
		cxprogram.ProgramRun.CxIrRunHalted = false
		cxprogram.ProgramRun.CxIrRunCallStackTop = 0
		cxprogram.ProgramRun.CxIrRunCallStack[0].Function = ast.CXFunctionGidNil
	}

	// debugging memory
	// if len(cxprogram.Memory) < 2000 {
	// 	fmt.Println("cxprogram.Memory", cxprogram.Memory)
	// }

	return nil
}

// timeWaitFinish waits for the rest of the wait at which the run returned.
func timeWaitFinish(cxprogram *ast.CXProgram) {
	cxprogram.ProgramRun.CxIrRunTimeWaiting = false
	previous := cxprogram.ProgramRun.CxIrRunState.CxRunStateCodeSet(runstate.CxRunStateCodeTimeWait)
	cxprogram.ProgramRun.CxIrRunHostReference.CxAbiCxIrRunHostReferenceClockWaitBlockFon()
	cxprogram.ProgramRun.CxIrRunState.CxRunStateCodeSet(previous)
}

// OBJMODEL: state.CXCallMng.CXCallCreate(), phase 4 #366.
// Now a constructor, site S1251.
func CallMake(prgrm *ast.CXProgram, op ast.CXFunctionGid) ast.CXCall {
	// OBJMODEL: state.CXCallMng.CXCallCreate(), phase 4 #366.
	// Now a value literal, site S1252.
	return ast.CXCall{
		Function:        op,
		ExpressionIndex: 0,
		FramePointer:    0,
		// Package:       pkg,
		// Program:       prgrm,
	}
}
