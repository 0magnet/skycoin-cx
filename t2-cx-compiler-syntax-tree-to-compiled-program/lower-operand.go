package lower

import (
	"fmt"

	assert "github.com/skycoin/skycoin-cx/t0-cx-runtime-invariant-asserts"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap and the GC roots. Only the run state is
	// read here, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// operand is one lowered operand, a byte offset the instruction reads or
// writes directly.
type operand struct {
	operandOffset    uint32
	operandFrame     bool
	operandSizeBytes uint32
}

// operandSet puts lowered in operand slot i of in, 0 to 3 for A to D.
func operandSet(prgrm *ast.CXProgram, in *ir.CxIrInstruction, i int, lowered operand) {
	var mode ir.CxIrInstructionMode
	switch i {
	case 0:
		in.CxIrInstructionA = lowered.operandOffset
		mode = ir.CxIrInstructionModeFrameA
	case 1:
		in.CxIrInstructionB = lowered.operandOffset
		mode = ir.CxIrInstructionModeFrameB
	case 2:
		in.CxIrInstructionC = lowered.operandOffset
		mode = ir.CxIrInstructionModeFrameC
	case 3:
		in.CxIrInstructionD = lowered.operandOffset
		mode = ir.CxIrInstructionModeFrameD
	default:
		assert.RunInvariantTrue(&prgrm.CxIrState.CxIrStateRunInvariant, false, assert.ViolationText(fmt.Sprintf("lower: operand slot %d", i)))
	}
	if lowered.operandFrame {
		in.CxIrInstructionMode |= mode
	}
}
