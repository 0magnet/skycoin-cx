package compileropcodes

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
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

func OpCxCompilerAppendSourceFile(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I32Set(prgrm, state.SourceFileAppend(state.LibraryImageStore, inputs[0].I64Get(prgrm), cxValueBytes(prgrm, &inputs[1]), inputs[2].I32Get(prgrm)))
}

func OpCxCompilerParseSourceFiles(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I64Set(prgrm, state.SourceParse(state.LibraryImageStore))
}

func OpCxAstReadErrorCount(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I32Set(prgrm, state.CxCompilerAstErrorCountReadFof(inputs[0].I64Get(prgrm)))
}

func OpCxAstConvertToCxIrImage(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I64Set(prgrm, state.CxCompilerAstToCxIrImageConvertFon(state.LibraryImageStore, inputs[0].I64Get(prgrm)))
}

func OpCxCompilerCompileSourceFiles(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I64Set(prgrm, state.CxCompilerSourceFilesCompileFon(state.LibraryImageStore))
}

func OpCxCompilerReadErrorCount(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I32Set(prgrm, state.ErrorCountGet())
}

func OpCxCompilerReadErrorText(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I32Set(prgrm, state.ErrorDescriptionRead(inputs[0].I32Get(prgrm), cxValueBytes(prgrm, &inputs[1])))
}

func OpCxCompilerReadErrorSourceLineNumber(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I32Set(prgrm, state.ErrorSourceLineGet(inputs[0].I32Get(prgrm)))
}

func OpCxAstReadPackageCount(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I32Set(prgrm, state.AstPackageCountGet(inputs[0].I64Get(prgrm)))
}

func OpCxAstPackageReadNameGid(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I64Set(prgrm, state.AstPackageNameGet(inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpCxAstPackageReadFunctionCount(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I32Set(prgrm, state.AstPackageFunctionCountGet(inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpCxAstPackageReadFunction(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I64Set(prgrm, state.AstPackageFunctionGet(state.LibraryTypeTable, inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm), inputs[2].I32Get(prgrm)))
}

func OpCxAstPackageReadStructCount(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I32Set(prgrm, state.AstPackageStructCountGet(inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpCxAstPackageReadStructType(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I64Set(prgrm, state.AstPackageStructGet(state.LibraryTypeTable, inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm), inputs[2].I32Get(prgrm)))
}

func OpCxAstPackageReadGlobalVariableCount(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I32Set(prgrm, state.AstPackageGlobalCountGet(inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpCxAstPackageReadGlobalVariableNameGid(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I64Set(prgrm, state.AstPackageGlobalNameGet(inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm), inputs[2].I32Get(prgrm)))
}

func OpCxAstRelease(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := LibraryStateOf(prgrm)
	outputs[0].I32Set(prgrm, state.AstRelease(inputs[0].I64Get(prgrm)))
}
