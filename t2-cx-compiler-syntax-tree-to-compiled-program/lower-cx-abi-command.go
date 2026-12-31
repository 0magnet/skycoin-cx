package lower

import (
	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap. Lowering reads the operators and
	// allocates nothing at run time, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// hostAbiCommand lowers a command of fixed size to op and its operands, which
// vm copies between the variables and the struct, see docs/IR.md. Every field
// is an i64. The outputs find their addresses before the command runs, as on
// the old loop.
func (s *state) hostAbiCommand(code []ir.CxIrInstruction, cxAtomicOp *ast.CXAtomicOperator, callee *ast.CXFunction, op ir.CxIrOpcode) ([]ir.CxIrInstruction, ReasonCode) {
	prgrm := s.stateProgram
	inputs := cxAtomicOp.InputsGet(prgrm)
	outputs := cxAtomicOp.OutputsGet(prgrm)
	calleeOutputCount := len(callee.OutputsGet(prgrm))
	if len(inputs) != len(callee.InputsGet(prgrm)) || len(outputs) > calleeOutputCount {
		return code, ReasonOperandCount
	}
	operands := make([]ir.CxIrInstruction, 0, len(inputs)+len(outputs))
	for i, signatureIndex := range inputs {
		if ast.CXTypeSignaturePassBy(prgrm, prgrm.CXTypeSignatureFromArrayGet(signatureIndex)) == opcodetable.PassByReference {
			return code, ReasonOperandByReference
		}
		var input operand
		var reason ReasonCode
		if code, input, reason = s.read(code, signatureIndex); reason != ReasonNone {
			return code, reason
		}
		if input.operandSizeBytes != cxabi.CxAbiCommandStructFieldSizeBytes {
			return code, ReasonOperandCount
		}
		in := ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeCallArg, CxIrInstructionC: hostAbiFieldOffset(i), CxIrInstructionN: cxabi.CxAbiCommandStructFieldSizeBytes}
		operandSet(prgrm, &in, 0, input)
		operands = append(operands, in)
	}
	// From the first output that needs a store on, every output goes through
	// scratch, so the outputs reach the variables in order.
	var stores []ir.CxIrInstruction
	for i, signatureIndex := range outputs {
		lowered, output, store, reason := s.writeBegin(code, signatureIndex, cxabi.CxAbiCommandStructFieldSizeBytes)
		if code = lowered; reason != ReasonNone {
			return code, reason
		}
		switch {
		case store.pendingStoreActive:
			stores = append(stores, store.pendingStoreInstr)
		case len(stores) > 0:
			move := ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeMove, CxIrInstructionN: cxabi.CxAbiCommandStructFieldSizeBytes}
			operandSet(prgrm, &move, 2, output)
			output = operand{operandOffset: s.scratch(cxabi.CxAbiCommandStructFieldSizeBytes), operandSizeBytes: cxabi.CxAbiCommandStructFieldSizeBytes}
			operandSet(prgrm, &move, 0, output)
			stores = append(stores, move)
		}
		in := ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeCallResult, CxIrInstructionA: hostAbiFieldOffset(len(inputs) + i), CxIrInstructionN: cxabi.CxAbiCommandStructFieldSizeBytes}
		if i == calleeOutputCount-1 {
			in.CxIrInstructionA = cxabi.CxAbiCommandStructHeaderOutputErrorCodeOffset
		}
		operandSet(prgrm, &in, 2, output)
		operands = append(operands, in)
	}
	code = append(code, ir.CxIrInstruction{CxIrInstructionOpcode: op, CxIrInstructionN: uint32(len(operands))})
	return append(append(code, operands...), stores...), ReasonNone
}

// hostAbiFieldOffset returns the offset of field index in its struct.
func hostAbiFieldOffset(index int) uint32 {
	return uint32(cxabi.CxAbiCommandStructHeaderSizeBytes + cxabi.CxAbiCommandStructFieldSizeBytes*index)
}

// hostAbiCommandFixedSize reports whether op is a command that hostAbiCommand lowers.
// A command with bytes uses the block at sp.
func hostAbiCommandFixedSize(op ir.CxIrOpcode) bool {
	return ir.OpcodeHostAbi(op) && !ir.OpcodeCxAbiCommandStructTypeCodeFindFof(op).CxAbiCommandStructTypeCodeVariableSizeCheckFof()
}
