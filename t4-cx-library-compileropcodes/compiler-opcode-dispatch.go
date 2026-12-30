package compileropcodes

import (
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// CompilerOpcodeDispatch runs the opcode code of opcodetable.OpcodeGroupCompiler on its operands
// and reports false for any other opcode.
func CompilerOpcodeDispatch(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch code {
	case 958:
		OpCxCompilerSourceFileAppendFon(prgrm, inputs, outputs)
	case 959:
		OpCxCompilerSourceFilesParseFon(prgrm, inputs, outputs)
	case 960:
		OpCxCompilerAstErrorCountReadFof(prgrm, inputs, outputs)
	case 961:
		OpCxCompilerAstToCxIrImageConvertFon(prgrm, inputs, outputs)
	case 962:
		OpCxCompilerSourceFilesCompileFon(prgrm, inputs, outputs)
	case 963:
		OpCxCompilerErrorCountReadFof(prgrm, inputs, outputs)
	case 964:
		OpCxCompilerErrorTextReadFon(prgrm, inputs, outputs)
	case 965:
		OpCxCompilerErrorSourceLineNumberReadFof(prgrm, inputs, outputs)
	case 966:
		OpCxAstPackageCountReadFof(prgrm, inputs, outputs)
	case 967:
		OpCxAstPackageNameGidReadFof(prgrm, inputs, outputs)
	case 968:
		OpCxAstPackageFunctionCountReadFof(prgrm, inputs, outputs)
	case 969:
		OpCxAstPackageFunctionReadFon(prgrm, inputs, outputs)
	case 970:
		OpCxAstPackageStructCountReadFof(prgrm, inputs, outputs)
	case 971:
		OpCxAstPackageStructTypeReadFon(prgrm, inputs, outputs)
	case 972:
		OpCxAstPackageGlobalVariableCountReadFof(prgrm, inputs, outputs)
	case 973:
		OpCxAstPackageGlobalVariableNameGidReadFof(prgrm, inputs, outputs)
	case 974:
		OpCxCompilerAstReleaseFon(prgrm, inputs, outputs)
	default:
		return false
	}
	return true
}
