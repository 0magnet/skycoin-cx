package interpreter

import (
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t2-cx-core-runstate"
	// GCREACH: t3-cx-core-ast owns the heap and the GC roots. Callback runs a nested old loop
	// inside a native opcode, see docs/GarbageCollector.md.
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// CxFunctionInNestedLoopExecuteFon runs the function gid names with inputs written to its frame in a
// nested loop, for the callbacks of t5-cx-library-graphics and the function
// values a Go function of t5-cx-library-gostd calls. It returns the frame
// pointer of the call, whose results stay in the frame until the next call.
// A call that does not fit raises a stack overflow and runs nothing.
func CxFunctionInNestedLoopExecuteFon(cxprogram *ast.CXProgram, gid ast.CXFunctionGid, inputs [][]byte) valuetypes.CxMemoryAddress {
	fn := cxprogram.CxIrState.CXFunctionMng.CXFunctionReadFof(gid)
	if !ast.CallPushCheck(cxprogram, fn) {
		return 0
	}
	line := cxprogram.ProgramRun.CxIrRunCallStack[cxprogram.ProgramRun.CxIrRunCallStackTop].ExpressionIndex
	previousCall := cxprogram.ProgramRun.CxIrRunCallStackTop
	cxprogram.ProgramRun.CxIrRunCallStackTop++
	newCall := &cxprogram.ProgramRun.CxIrRunCallStack[cxprogram.ProgramRun.CxIrRunCallStackTop]
	newCall.Function = gid
	newCall.ExpressionIndex = 0
	newCall.FramePointer = cxprogram.Stack.Pointer
	cxprogram.Stack.Pointer += fn.FrameSizeBytes
	newFP := newCall.FramePointer

	// wiping next mem frame (removing garbage)
	for c := valuetypes.CxMemoryAddress(0); c < fn.FrameSizeBytes; c++ {
		cxprogram.Memory[newFP+c] = 0
	}

	newCallOperatorInputs := fn.InputsGet(cxprogram)
	for i, inp := range inputs {
		// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureReadFof(gid), phase 5 #332.
		// Now an arena getter, site S1247.
		newCallOperatorInputTypeSig := cxprogram.CXTypeSignatureFromArrayGet(newCallOperatorInputs[i])
		valuetypes.SliceByteWrite(cxprogram.Memory, ast.FinalOffsetGet(cxprogram, newFP, nil, newCallOperatorInputTypeSig), inp)
	}

	var maxOps = 0

	// The nested loop has its own operand buffers, sized before the run, as
	// the outer loop is in the middle of an opcode with its own (#407).
	values := cxprogram.RunCallbackValues(cxprogram.ProgramRun.CxIrRunCallbackDepth)
	cxprogram.ProgramRun.CxIrRunCallbackDepth++
	previous := cxprogram.ProgramRun.CxIrRunState.CxRunStateCodeSet(runstate.CxRunStateCodeInstructionsExecute)
	err := runLoop(cxprogram, true, maxOps, previousCall, &values.CallbackValuesInputs, &values.CallbackValuesOutputs)
	cxprogram.ProgramRun.CxIrRunState.CxRunStateCodeSet(previous)
	cxprogram.ProgramRun.CxIrRunCallbackDepth--
	if err != nil {
		ast.RuntimeFaultRaise(cxprogram, valuetypes.CXInternalError)
	}
	// The frames of a runtime error stay for the printer.
	if cxprogram.RuntimeFaultRaised() {
		return newFP
	}

	cxprogram.ProgramRun.CxIrRunCallStackTop = previousCall
	cxprogram.ProgramRun.CxIrRunCallStack[cxprogram.ProgramRun.CxIrRunCallStackTop].ExpressionIndex = line
	return newFP
}
