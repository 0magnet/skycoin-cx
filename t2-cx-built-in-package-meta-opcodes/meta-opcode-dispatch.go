package metaopcodes

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// MetaOpcodeDispatch runs the opcode code of opcodetable.OpcodeGroupMeta on its operands
// and reports false for any other opcode.
func MetaOpcodeDispatch(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch code {
	case 908:
		OpCxStructDefinitionStart(prgrm, inputs, outputs)
	case 909:
		OpCxStructDefinitionAppendField(prgrm, inputs, outputs)
	case 910:
		OpCxStructDefinitionAppendMethod(prgrm, inputs, outputs)
	case 911:
		OpCxStructDefinitionFinish(prgrm, inputs, outputs)
	case 912:
		OpCxArrayTypeCreate(prgrm, inputs, outputs)
	case 913:
		OpCxSliceTypeCreate(prgrm, inputs, outputs)
	case 914:
		OpCxPointerTypeCreate(prgrm, inputs, outputs)
	case 915:
		OpCxFunctionDefinitionStart(prgrm, inputs, outputs)
	case 916:
		OpCxFunctionDefinitionAppendInput(prgrm, inputs, outputs)
	case 917:
		OpCxFunctionDefinitionAppendOutput(prgrm, inputs, outputs)
	case 918:
		OpCxFunctionDefinitionFinish(prgrm, inputs, outputs)
	case 919:
		OpCxPackageDefinitionStart(prgrm, inputs, outputs)
	case 920:
		OpCxPackageDefinitionFinish(prgrm, inputs, outputs)
	case 921:
		OpCxPackageDefinitionReadNameGid(prgrm, inputs, outputs)
	case 922:
		OpCxStringPoolAppendText(prgrm, inputs, outputs)
	default:
		return false
	}
	return true
}
