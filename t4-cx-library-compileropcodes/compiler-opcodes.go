package compileropcodes

import (
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// PackageRegister adds the compiler package to prgrm. The functions of
// sys/compiler are the opcodes of opcodetable.OpcodeGroupCompiler, which
// CompilerOpcodeDispatch runs on the old loop and VmOpcodeRun on vm
// (decision D152).
func PackageRegister(prgrm *ast.CXProgram) {
	compilerPkg := ast.PackageMake(prgrm.CXProgramNameIntern("compiler"))
	prgrm.PackageAdd(compilerPkg)
}

// cxValueBytes returns the memory of a buffer input, nil when it lies outside
// memory.
func cxValueBytes(prgrm *ast.CXProgram, cxValue *ast.CXValue) []byte {
	end := uint64(cxValue.Offset) + uint64(cxValue.SizeBytes)
	if end > uint64(len(prgrm.Memory)) {
		return nil
	}
	return prgrm.Memory[cxValue.Offset:end]
}

func OpCxCompilerSourceFileAppendFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I32Set(prgrm, state.SourceFileAppend(state.LibraryImageStore, inputs[0].I64Get(prgrm), cxValueBytes(prgrm, &inputs[1]), inputs[2].I32Get(prgrm)))
}

func OpCxCompilerSourceFilesParseFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I64Set(prgrm, state.SourceParse(state.LibraryImageStore))
}

func OpCxCompilerAstErrorCountReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I32Set(prgrm, state.CxCompilerAstErrorCountReadFof(inputs[0].I64Get(prgrm)))
}

func OpCxCompilerAstToCxIrImageConvertFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I64Set(prgrm, state.CxCompilerAstToCxIrImageConvertFon(state.LibraryImageStore, inputs[0].I64Get(prgrm)))
}

func OpCxCompilerSourceFilesCompileFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I64Set(prgrm, state.CxCompilerSourceFilesCompileFon(state.LibraryImageStore))
}

func OpCxCompilerErrorCountReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I32Set(prgrm, state.ErrorCountGet())
}

func OpCxCompilerErrorTextReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I32Set(prgrm, state.ErrorDescriptionRead(inputs[0].I32Get(prgrm), cxValueBytes(prgrm, &inputs[1])))
}

func OpCxCompilerErrorSourceLineNumberReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I32Set(prgrm, state.ErrorSourceLineGet(inputs[0].I32Get(prgrm)))
}

func OpCxAstPackageCountReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I32Set(prgrm, state.AstPackageCountGet(inputs[0].I64Get(prgrm)))
}

func OpCxAstPackageNameGidReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I64Set(prgrm, state.AstPackageNameGet(inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpCxAstPackageFunctionCountReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I32Set(prgrm, state.AstPackageFunctionCountGet(inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpCxAstPackageFunctionReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I64Set(prgrm, state.AstPackageFunctionGet(state.LibraryTypeTable, inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm), inputs[2].I32Get(prgrm)))
}

func OpCxAstPackageStructCountReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I32Set(prgrm, state.AstPackageStructCountGet(inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpCxAstPackageStructTypeReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I64Set(prgrm, state.AstPackageStructGet(state.LibraryTypeTable, inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm), inputs[2].I32Get(prgrm)))
}

func OpCxAstPackageGlobalVariableCountReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I32Set(prgrm, state.AstPackageGlobalCountGet(inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpCxAstPackageGlobalVariableNameGidReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I64Set(prgrm, state.AstPackageGlobalNameGet(inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm), inputs[2].I32Get(prgrm)))
}

func OpCxCompilerAstReleaseFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I32Set(prgrm, state.AstRelease(inputs[0].I64Get(prgrm)))
}
