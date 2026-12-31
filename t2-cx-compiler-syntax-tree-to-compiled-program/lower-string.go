package lower

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap. Lowering emits the vm heap
	// opcodes and allocates nothing, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// strConcatenation lowers string.Concatenate, a new str on the heap.
func (s *state) strConcatenation(code []ir.CxIrInstruction, inputs []ast.CXTypeSignatureIndex, outputs []ast.CXTypeSignatureIndex) ([]ir.CxIrInstruction, ReasonCode) {
	if len(inputs) != 2 || len(outputs) != 1 {
		return code, ReasonOperandCount
	}
	in := ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeStrConcatenation}
	for i, signatureIndex := range inputs {
		var inputOperand operand
		var reason ReasonCode
		if code, inputOperand, reason = s.read(code, signatureIndex); reason != ReasonNone {
			return code, reason
		}
		operandSet(s.stateProgram, &in, i, inputOperand)
	}
	return s.strWrite(code, in, outputs[0], nil)
}

// sprintf lowers a sprintf whose format is a str literal as printf, writing
// to the format buffer, which then becomes a new str on the heap.
func (s *state) sprintf(code []ir.CxIrInstruction, inputs []ast.CXTypeSignatureIndex, outputs []ast.CXTypeSignatureIndex) ([]ir.CxIrInstruction, ReasonCode) {
	if len(inputs) == 0 || len(outputs) != 1 {
		return code, ReasonOperandCount
	}
	code, steps, values, reason := s.printfValues(code, inputs)
	if reason != ReasonNone {
		return code, reason
	}
	return s.strWrite(code, ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeStrOfFormat}, outputs[0], func(code []ir.CxIrInstruction) []ir.CxIrInstruction {
		return s.printfEmit(code, steps, values, true)
	})
}

// strWrite appends in, which writes a new str to its output C, and the
// collection that follows an allocation. The output address is computed
// before the instructions of before, as the old loop computes it before
// it runs the opcode.
func (s *state) strWrite(code []ir.CxIrInstruction, in ir.CxIrInstruction, output ast.CXTypeSignatureIndex, before func([]ir.CxIrInstruction) []ir.CxIrInstruction) ([]ir.CxIrInstruction, ReasonCode) {
	code, destination, store, reason := s.writeBegin(code, output, machinePointerSizeBytes)
	if reason != ReasonNone {
		return code, reason
	}
	if before != nil {
		code = before(code)
	}
	operandSet(s.stateProgram, &in, 2, destination)
	s.stateHeapUsed = true
	return append(writeEnd(append(code, in), store), ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeHeapCollect}), ReasonNone
}

// strSubstring lowers string.CopySubstringByByteRange: the range goes to the
// format buffer after its check, then becomes a new str as in sprintf.
func (s *state) strSubstring(code []ir.CxIrInstruction, inputs []ast.CXTypeSignatureIndex, outputs []ast.CXTypeSignatureIndex) ([]ir.CxIrInstruction, ReasonCode) {
	if len(inputs) != 3 || len(outputs) != 1 {
		return code, ReasonOperandCount
	}
	in := ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeFormatSubstr}
	for i, signatureIndex := range inputs {
		var inputOperand operand
		var reason ReasonCode
		if code, inputOperand, reason = s.read(code, signatureIndex); reason != ReasonNone {
			return code, reason
		}
		operandSet(s.stateProgram, &in, i, inputOperand)
	}
	return s.strWrite(code, ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeStrOfFormat}, outputs[0], func(code []ir.CxIrInstruction) []ir.CxIrInstruction {
		return append(code, in)
	})
}

// strOfInteger lowers i32.str and i64.str, the decimal text of an integer of
// type typ formatted as sprintf %d formats it.
func (s *state) strOfInteger(code []ir.CxIrInstruction, inputs []ast.CXTypeSignatureIndex, outputs []ast.CXTypeSignatureIndex, typ valuetypes.CxTypeCode) ([]ir.CxIrInstruction, ReasonCode) {
	if len(inputs) != 1 || len(outputs) != 1 {
		return code, ReasonOperandCount
	}
	code, inputOperand, reason := s.read(code, inputs[0])
	if reason != ReasonNone {
		return code, reason
	}
	in := ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeFormatValue, CxIrInstructionM: uint32(typ), CxIrInstructionN: 'd'}
	operandSet(s.stateProgram, &in, 0, inputOperand)
	return s.strWrite(code, ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeStrOfFormat}, outputs[0], func(code []ir.CxIrInstruction) []ir.CxIrInstruction {
		return append(code, in)
	})
}

// sliceOfStr lowers string.ConvertStringToBytes, a new []ui8 on the heap.
func (s *state) sliceOfStr(code []ir.CxIrInstruction, inputs []ast.CXTypeSignatureIndex, outputs []ast.CXTypeSignatureIndex) ([]ir.CxIrInstruction, ReasonCode) {
	if len(inputs) != 1 || len(outputs) != 1 {
		return code, ReasonOperandCount
	}
	code, inputOperand, reason := s.read(code, inputs[0])
	if reason != ReasonNone {
		return code, reason
	}
	in := ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeSliceOfStr}
	operandSet(s.stateProgram, &in, 0, inputOperand)
	return s.strWrite(code, in, outputs[0], nil)
}
