package lower

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap. Lowering reads the operators and
	// allocates nothing at run time, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// timeSleep lowers time.ClockMonotonicWaitMilliseconds to the wait command with the type of its i32
// milliseconds in InstrM. False leaves the call to the old loop.
func (s *state) timeSleep(code []ir.CxIrInstruction, inputs []ast.CXTypeSignatureIndex) ([]ir.CxIrInstruction, bool) {
	if len(inputs) != 1 {
		return code, false
	}
	lowered, milliseconds, reason := s.read(code, inputs[0])
	if reason != ReasonNone {
		return code, false
	}
	in := ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeHostAbiClockMonotonicWaitNanoseconds, CxIrInstructionM: uint32(valuetypes.CxTypeCodeI32)}
	operandSet(s.stateProgram, &in, 0, milliseconds)
	return append(lowered, in), true
}
