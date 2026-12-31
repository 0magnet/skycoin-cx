package ast

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// AtomicOperatorNativeRun runs the native operator of the atomic operator at
// atomicOperatorIndex with its frame at framePointer, the step of the old
// loop, for OpcodeOldLoopOperatorRun of vm. The operands get no expression,
// which only the jump opcodes read. A runtime error or a panic is left in
// prgrm.ProgramRun.CxIrRunRuntimeError, as RunCxAst leaves it.
func AtomicOperatorNativeRun(prgrm *CXProgram, atomicOperatorIndex int, framePointer valuetypes.CxMemoryAddress) {
	defer RuntimeError(prgrm)
	cxAtomicOp, err := prgrm.CXAtomicOpGet(atomicOperatorIndex)
	if err != nil {
		RuntimeFaultRaise(prgrm, err)
		return
	}
	callee := prgrm.CxIrState.CxIrStateFunctionGetOrNil(cxAtomicOp.Callee)
	if callee == nil || !callee.BuiltIn() {
		RuntimeFaultRaise(prgrm, RuntimeOpcodeUnlinked(0))
		return
	}
	if err := stepNativeRun(prgrm, nil, cxAtomicOp, callee, &prgrm.ProgramRun.CxIrRunInputValues, &prgrm.ProgramRun.CxIrRunOutputValues, framePointer); err != nil {
		RuntimeFaultRaise(prgrm, err)
	}
}
