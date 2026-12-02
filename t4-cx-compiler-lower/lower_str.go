package lower

import (
	"github.com/skycoin/skycoin-cx/t2-cx-runtime-ir"
	// GCREACH: t3-cx-core-ast owns the heap. Lowering emits the vm heap
	// opcodes and allocates nothing, see docs/GarbageCollector.md.
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// strConcatenation lowers string.Concatenation, a new str on the heap.
func (s *state) strConcatenation(code []ir.Instr, inputs []ast.CXTypeSignatureIndex, outputs []ast.CXTypeSignatureIndex) ([]ir.Instr, ReasonCode) {
	if len(inputs) != 2 || len(outputs) != 1 {
		return code, ReasonOperandCount
	}
	in := ir.Instr{InstrOpcode: ir.OpcodeStrConcatenation}
	for i, signatureIndex := range inputs {
		var value operand
		var reason ReasonCode
		if code, value, reason = s.read(code, signatureIndex); reason != ReasonNone {
			return code, reason
		}
		operandSet(&in, i, value)
	}
	return s.strWrite(code, in, outputs[0], nil)
}

// sprintf lowers a sprintf whose format is a str literal as printf, writing
// to the format buffer, which then becomes a new str on the heap.
func (s *state) sprintf(code []ir.Instr, inputs []ast.CXTypeSignatureIndex, outputs []ast.CXTypeSignatureIndex) ([]ir.Instr, ReasonCode) {
	if len(inputs) == 0 || len(outputs) != 1 {
		return code, ReasonOperandCount
	}
	code, steps, values, reason := s.printfValues(code, inputs)
	if reason != ReasonNone {
		return code, reason
	}
	return s.strWrite(code, ir.Instr{InstrOpcode: ir.OpcodeStrOfFormat}, outputs[0], func(code []ir.Instr) []ir.Instr {
		return s.printfEmit(code, steps, values, true)
	})
}

// strWrite appends in, which writes a new str to its output C, and the
// collection that follows an allocation. The output address is computed
// before the instructions of before, as the old loop computes it before
// it runs the opcode.
func (s *state) strWrite(code []ir.Instr, in ir.Instr, output ast.CXTypeSignatureIndex, before func([]ir.Instr) []ir.Instr) ([]ir.Instr, ReasonCode) {
	code, destination, store, reason := s.writeBegin(code, output, machinePointerSize)
	if reason != ReasonNone {
		return code, reason
	}
	if before != nil {
		code = before(code)
	}
	operandSet(&in, 2, destination)
	s.stateHeapUsed = true
	return append(writeEnd(append(code, in), store), ir.Instr{InstrOpcode: ir.OpcodeHeapCollect}), ReasonNone
}
