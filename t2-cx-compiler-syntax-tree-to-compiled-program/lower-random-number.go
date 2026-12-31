package lower

import (
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap. Lowering reads the operators and
	// allocates nothing at run time, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// randomNumber lowers a rand opcode, i8.rand to f64.rand, to the random command
// with the type of the number in InstrM. False leaves the call to the old loop.
func (s *state) randomNumber(code []ir.CxIrInstruction, opcode int, inputs []ast.CXTypeSignatureIndex, outputs []ast.CXTypeSignatureIndex) ([]ir.CxIrInstruction, bool) {
	signature := opcodetable.OpcodeSignatureOf(opcode)
	if len(inputs) != int(signature.OpcodeSignatureInputCount) || len(inputs) > 2 || len(outputs) != 1 || signature.OpcodeSignatureOutputCount != 1 {
		return code, false
	}
	typeCode := signature.OpcodeSignatureOutputs()[0].OpcodeParameterType
	in := ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeHostAbiRandomNumberGenerateI64, CxIrInstructionM: uint32(typeCode)}
	lowered := code
	for i, signatureIndex := range inputs {
		var input operand
		var reason ReasonCode
		if lowered, input, reason = s.read(lowered, signatureIndex); reason != ReasonNone {
			return code, false
		}
		operandSet(s.stateProgram, &in, i, input)
	}
	lowered, output, store, reason := s.writeBegin(lowered, outputs[0], uint32(typeCode.CxTypeCodeSizeInBytesReadFof()))
	if reason != ReasonNone {
		return code, false
	}
	operandSet(s.stateProgram, &in, 2, output)
	return writeEnd(append(lowered, in), store), true
}
