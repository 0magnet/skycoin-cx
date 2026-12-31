package compileropcodes

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// CompilerOpcodeDispatch runs the opcode code of opcodetable.OpcodeGroupCompiler on its operands
// and reports false for any other opcode.
func CompilerOpcodeDispatch(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch code {
	case 958:
		OpCxCompilerAppendSourceFile(prgrm, inputs, outputs)
	case 959:
		OpCxCompilerParseSourceFiles(prgrm, inputs, outputs)
	case 960:
		OpCxAstReadErrorCount(prgrm, inputs, outputs)
	case 961:
		OpCxAstConvertToCxIrImage(prgrm, inputs, outputs)
	case 962:
		OpCxCompilerCompileSourceFiles(prgrm, inputs, outputs)
	case 963:
		OpCxCompilerReadErrorCount(prgrm, inputs, outputs)
	case 964:
		OpCxCompilerReadErrorText(prgrm, inputs, outputs)
	case 965:
		OpCxCompilerReadErrorSourceLineNumber(prgrm, inputs, outputs)
	case 966:
		OpCxAstReadPackageCount(prgrm, inputs, outputs)
	case 967:
		OpCxAstPackageReadNameGid(prgrm, inputs, outputs)
	case 968:
		OpCxAstPackageReadFunctionCount(prgrm, inputs, outputs)
	case 969:
		OpCxAstPackageReadFunction(prgrm, inputs, outputs)
	case 970:
		OpCxAstPackageReadStructCount(prgrm, inputs, outputs)
	case 971:
		OpCxAstPackageReadStructType(prgrm, inputs, outputs)
	case 972:
		OpCxAstPackageReadGlobalVariableCount(prgrm, inputs, outputs)
	case 973:
		OpCxAstPackageReadGlobalVariableNameGid(prgrm, inputs, outputs)
	case 974:
		OpCxAstRelease(prgrm, inputs, outputs)
	default:
		return false
	}
	return true
}
