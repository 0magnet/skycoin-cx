// Package embedding compiles CX programs inside a Go program that embeds CX,
// as many times as it likes, the way the cx command compiles its files.
package embedding

import (
	"errors"

	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	compileropcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-compiler-opcodes"
	graphics "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-graphics-and-sound-opcodes"
	netopcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-net-opcodes"
	fileopcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-os-file-and-osproc-opcodes"
	registry "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-registration-of-all-packages"
	parsing "github.com/skycoin/skycoin-cx/t2-cx-compiler-source-to-syntax-tree"
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
	printer "github.com/skycoin/skycoin-cx/t2-cx-runtime-program-error-printer"
	compilehost "github.com/skycoin/skycoin-cx/t3-cx-terminal-program-imported-source-files-for-compiler"
)

// LibrariesConstantTableMakeFof returns the constants of cx and of the libraries. A host
// makes the table once and gives it to each compile, which only reads it.
func LibrariesConstantTableMakeFof() *astbuild.CompilerConstantTable {
	table := astbuild.CompilerConstantTableMakeFof()
	fileopcodes.ConstantsInit(table.CompilerConstantTableI32AddFon)
	netopcodes.ConstantsInit(table.CompilerConstantTableI32AddFon)
	graphics.ConstantsInit(table.CompilerConstantTableI32AddFon)
	table.CompilerConstantTableNames.NativeNameIndexSort()
	return table
}

// CxAstWithPackagesMakeFof is a program with the native packages, as cx makes it before it
// parses. The host sets its ProgramLibrariesEnabled, see LibrariesDefault,
// and ProgramOperationsEnabled before the compile.
func CxAstWithPackagesMakeFof() *ast.CXProgram {
	prgrm := registry.CxAstWithoutPackagesMakeFof()
	registry.PackagesRegister(prgrm)
	return prgrm
}

// LibrariesDefault marks the libraries a program may call when the host
// enables none, as cx without --enable.
func LibrariesDefault() (enabled [opcodetable.LibraryCount]bool) {
	for _, library := range opcodetable.LibraryTable {
		enabled[library.LibraryDefinitionCode] = library.LibraryDefinitionEnabledDefault
	}
	return enabled
}

// CompilerStateReset starts a compile with compileState: it clears what a compile before
// left there, and the error flag and heap offset of the program. It gives the program the
// Go compiler of sys/compiler, and the files and target of this computer where it has none.
func CompilerStateReset(compileState *astbuild.CxCompileState) {
	prgrm, constants := compileState.CxCompileStateAst, compileState.CxCompileStateConstants
	compilehost.CompileHostProvide(prgrm)
	compileropcodes.LibraryCompilerSet(prgrm, CxSourceCompilerInGo{CxSourceCompilerInGoRunning: prgrm, CxSourceCompilerInGoConstants: constants})
	*compileState = *astbuild.CxCompileStateMakeFof(prgrm, constants)
	prgrm.CxIrState.CompileErrorList.CompileErrorListFailed = false
	prgrm.Heap.GlobalsOffset = 0
}

// CxSourcesIntoCxAstCompileFon compiles sources, named by fileNames, into prgrm with its
// *init, after CompilerStateReset. It returns the compile error lines as cx
// prints them, and parsing.ErrCompilation when there are errors.
func CxSourcesIntoCxAstCompileFon(prgrm *ast.CXProgram, constants *astbuild.CompilerConstantTable, fileNames []ast.CXSourceFilePathText, sources []string) ([]string, error) {
	compileState := astbuild.CxCompileStateMakeFof(prgrm, constants)
	CompilerStateReset(compileState)
	err := parsing.SourceStringsParseQuiet(compileState, sources, fileNames)
	if !SyntaxErrorsReported(prgrm, err) {
		if _, missing := prgrm.FunctionGet(prgrm.CxIrState.CxIrStateNameMain, prgrm.CxIrState.CxIrStateNameMain); missing != nil {
			MainPackageAdd(compileState)
		}
		if initError := parsing.SysInitFunctionAdd(compileState); initError != nil && err == nil {
			err = errors.Join(parsing.ErrCompilation, initError)
		}
		compileState.CxCompileStateLineSourceIndex = 0
	}
	if prgrm.CxIrState.CompileErrorList.CompileErrorListFailed && err == nil {
		err = parsing.ErrCompilation
	}
	return compileErrorTexts(prgrm), err
}

// compileErrorTexts returns the compile errors of prgrm as cx prints them.
func compileErrorTexts(prgrm *ast.CXProgram) []string {
	_, texts := printer.CompileErrorsCollect(prgrm)
	lines := make([]string, len(texts))
	for index, text := range texts {
		lines[index] = string(text)
	}
	return lines
}

// MainPackageAdd adds a main package with an empty main function to prgrm.
func MainPackageAdd(compileState *astbuild.CxCompileState) {
	prgrm := compileState.CxCompileStateAst
	// OBJMODEL: state.CXPackageMng.CXPackageCreate(), phase 4 #361.
	// Now a constructor call, site S0058.
	mod := ast.PackageMake(prgrm.CxIrState.CxIrStateNameMain)
	// OBJMODEL: state.CXPackageMng.CXPackageCreate(), phase 4 #361.
	// Now an arena insert, site S0059.
	modIdx := prgrm.PackageAdd(mod)
	// OBJMODEL: state.CXPackageMng.CXPackageFind(gid), phase 5 #362.
	// Now an arena getter, site S0060.
	modPkg := &prgrm.CXPackages[modIdx]
	_, fn := ast.FunctionMake(prgrm, prgrm.CxIrState.CxIrStateNameMain, compileState.CxCompileStateFile, compileState.CxCompileStateLineSourceIndex)
	modPkg.FunctionAdd(prgrm, fn)
}
