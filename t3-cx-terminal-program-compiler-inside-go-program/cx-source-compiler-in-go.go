package embedding

import (
	assert "github.com/skycoin/skycoin-cx/t0-cx-runtime-invariant-asserts"
	output "github.com/skycoin/skycoin-cx/t0-cx-runtime-program-output-writer"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	compileropcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-compiler-opcodes"
	parsing "github.com/skycoin/skycoin-cx/t2-cx-compiler-source-to-syntax-tree"
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
	printer "github.com/skycoin/skycoin-cx/t2-cx-runtime-program-error-printer"
	programrun "github.com/skycoin/skycoin-cx/t3-cx-terminal-program-virtual-machine-or-interpreter-choice"
)

// CxSourceCompilerInGo is the Go compiler of sys/compiler (decision D152). It compiles a
// program as cx does, into a fresh program with a compile state of its own.
type CxSourceCompilerInGo struct {
	CxSourceCompilerInGoRunning   *ast.CXProgram // the program that runs and calls the compiler
	CxSourceCompilerInGoConstants *astbuild.CompilerConstantTable
}

// CompilerSourcesParse compiles sources named by names as cx compiles the
// files of its command line, with the operations and output mode of the
// program that runs.
func (compiler CxSourceCompilerInGo) CompilerSourcesParse(names [][]byte, sources [][]byte, operations *opcodetable.OpcodeSet, mode output.CxIrRunOutputMode) (parse compileropcodes.CompilerParse) {
	// The compiled program is a run of its own, so its failed check is an error
	// for the program that compiles it.
	defer assert.RunInvariantCatch(func(failure *assert.RunInvariantFailure) {
		parse = compileropcodes.CompilerParse{CompilerParseErrors: []compileropcodes.CompilerError{{CompilerErrorText: []byte("error: " + failure.Error())}}}
	})
	prgrm := CxAstWithPackagesMakeFof()
	if running := compiler.CxSourceCompilerInGoRunning; running != nil {
		prgrm.ProgramSourcePath = running.ProgramSourcePath
		prgrm.ProgramDebugGoStack = running.ProgramDebugGoStack
	}
	builtinPackages := len(prgrm.CXPackages)
	prgrm.ProgramOperationsEnabled = *operations
	prgrm.ProgramExtensionLibrariesCopy()
	prgrm.ProgramOutputMode = mode
	compileState := astbuild.CxCompileStateMakeFof(prgrm, compiler.CxSourceCompilerInGoConstants)
	CompilerStateReset(compileState)
	fileNames := make([]ast.CXSourceFilePathText, len(names))
	texts := make([]string, len(sources))
	for i := range names {
		fileNames[i], texts[i] = ast.CXSourceFilePathText(names[i]), string(sources[i])
	}
	err := parsing.SourceStringsParseQuiet(compileState, texts, fileNames)
	prgrm = compileState.CxCompileStateAst
	syntax := SyntaxErrorsReported(prgrm, err)
	if !syntax {
		if _, missing := prgrm.FunctionGet(prgrm.CxIrState.CxIrStateNameMain, prgrm.CxIrState.CxIrStateNameMain); missing != nil {
			MainPackageAdd(compileState)
		}
		if err := parsing.SysInitFunctionAdd(compileState); err != nil {
			parse.CompilerParseErrors = append(parse.CompilerParseErrors, compileropcodes.CompilerError{CompilerErrorText: []byte("error: initializing *init: " + err.Error())})
		}
		compileState.CxCompileStateLineSourceIndex = 0
	}
	lines, errorTexts := printer.CompileErrorsCollect(prgrm)
	for i, text := range errorTexts {
		parse.CompilerParseErrors = append(parse.CompilerParseErrors, compileropcodes.CompilerError{CompilerErrorLine: int32(lines[i]), CompilerErrorText: text})
	}
	if syntax {
		if len(parse.CompilerParseErrors) == 0 {
			parse.CompilerParseErrors = append(parse.CompilerParseErrors, compileropcodes.CompilerError{CompilerErrorText: []byte("error: " + err.Error())})
		}
		return parse
	}
	if prgrm.CxIrState.CompileErrorList.CompileErrorListFailed && len(parse.CompilerParseErrors) == 0 {
		parse.CompilerParseErrors = append(parse.CompilerParseErrors, compileropcodes.CompilerError{CompilerErrorText: []byte("error: " + parsing.ErrCompilation.Error())})
	}
	parse.CompilerParseProgram = prgrm
	compilerPackagesRead(prgrm, builtinPackages, &parse)
	return parse
}

// CxSourceCompilerAstToCxIrImageFileConvertFof lowers prgrm to the image cx build --target=image
// writes, byte for byte.
func (CxSourceCompilerInGo) CxSourceCompilerAstToCxIrImageFileConvertFof(prgrm *ast.CXProgram) (imageFile []byte, errorText []byte) {
	// The compiled program is a run of its own, so its failed check is an error
	// for the program that compiles it.
	defer assert.RunInvariantCatch(func(failure *assert.RunInvariantFailure) {
		imageFile, errorText = nil, []byte("error: "+failure.Error())
	})
	image, problem, _ := programrun.ExecutorImageBuild(prgrm)
	if problem != "" {
		return nil, []byte("error: " + problem)
	}
	return ir.CxIrImageToFileBytesEncodeFof(&image), nil
}
