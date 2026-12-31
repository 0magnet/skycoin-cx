package llvm

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
)

// OpcodeFact is what the LLVM target knows of a scalar image opcode, in line
// with its row of constants.OpcodeDefinitionTable. OpcodeFactOperation is the
// part of the name after the dot, the target type of a conversion.
// OpcodeFactResult is types.UNDEFINED for no output. OpcodeFactTemplate is the
// inline LLVM IR of the opcode (docs/LlvmTarget.md), and "" for an opcode that
// calls its runtime function (decision D10).
type OpcodeFact struct {
	OpcodeFactName      opcodetable.CXBuiltinName
	OpcodeFactOperation OpcodeOperationName
	OpcodeFactType      valuetypes.CxTypeCode
	OpcodeFactInputs    uint8
	OpcodeFactResult    valuetypes.CxTypeCode
	OpcodeFactTemplate  OpcodeTemplateText
}

// OpcodeFactOf returns the fact of op, with an empty name for an opcode that
// is not scalar.
func OpcodeFactOf(op ir.CxIrOpcode) OpcodeFact {
	if op >= ir.OpcodeCount {
		return OpcodeFact{}
	}
	return opcodeFacts[op]
}
