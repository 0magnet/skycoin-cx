package serializeopcodes

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// SerializeOpcodeDispatch runs the opcode code of opcodetable.OpcodeGroupSerialize on its operands
// and reports false for any other opcode.
func SerializeOpcodeDispatch(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch code {
	case 905:
		OpCxTypeComputeEncodedSizeInBytes(prgrm, inputs, outputs)
	case 906:
		OpCxValueEncodeToBytes(prgrm, inputs, outputs)
	case 907:
		OpCxValueDecodeFromBytes(prgrm, inputs, outputs)
	default:
		return false
	}
	return true
}
