package metaopcodes

import (
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// MetaOpcodeDispatch runs the opcode code of opcodetable.OpcodeGroupMeta on its operands
// and reports false for any other opcode.
func MetaOpcodeDispatch(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch code {
	case 908:
		OpCxStructDefinitionStartFon(prgrm, inputs, outputs)
	case 909:
		OpCxStructDefinitionFieldAppendFon(prgrm, inputs, outputs)
	case 910:
		OpCxStructDefinitionMethodAppendFon(prgrm, inputs, outputs)
	case 911:
		OpCxStructDefinitionFinishFon(prgrm, inputs, outputs)
	case 912:
		OpCxArrayTypeCreateFon(prgrm, inputs, outputs)
	case 913:
		OpCxSliceTypeCreateFon(prgrm, inputs, outputs)
	case 914:
		OpCxPointerTypeCreateFon(prgrm, inputs, outputs)
	case 915:
		OpCxFunctionDefinitionStartFon(prgrm, inputs, outputs)
	case 916:
		OpCxFunctionDefinitionInputAppendFon(prgrm, inputs, outputs)
	case 917:
		OpCxFunctionDefinitionOutputAppendFon(prgrm, inputs, outputs)
	case 918:
		OpCxFunctionDefinitionFinishFon(prgrm, inputs, outputs)
	case 919:
		OpCxPackageDefinitionStartFon(prgrm, inputs, outputs)
	case 920:
		OpCxPackageDefinitionFinishFon(prgrm, inputs, outputs)
	case 921:
		OpCxPackageDefinitionNameGidReadFof(prgrm, inputs, outputs)
	case 922:
		OpCxStringPoolTextAppendFon(prgrm, inputs, outputs)
	default:
		return false
	}
	return true
}
