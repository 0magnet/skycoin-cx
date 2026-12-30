package serializeopcodes

import (
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// SerializeOpcodeDispatch runs the opcode code of opcodetable.OpcodeGroupSerialize on its operands
// and reports false for any other opcode.
func SerializeOpcodeDispatch(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch code {
	case 905:
		OpCxTypeEncodedSizeInBytesComputeFof(prgrm, inputs, outputs)
	case 906:
		OpCxValueToBytesEncodeFon(prgrm, inputs, outputs)
	case 907:
		OpCxValueFromBytesDecodeFon(prgrm, inputs, outputs)
	default:
		return false
	}
	return true
}
