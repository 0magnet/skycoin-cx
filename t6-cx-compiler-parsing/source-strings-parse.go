package parsing

import (
	"bytes"
	"errors"
	"strings"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"

	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-printer" // thin: only CompileErrorsPrint; no depth gain
)

// ErrCompilation is returned by SourceStringsParse when the source has
// parse or compile errors. The errors themselves are printed to stdout.
var ErrCompilation = errors.New("compilation error")

// SourceStringsParse parses CX source held in memory into the program of compileState.
// It returns on errors instead of exiting, so the parser can be embedded in
// a long running process.
func SourceStringsParse(compileState *astbuild.CxCompileState, sourceCodeStrings []string, fileNames []ast.CXSourceFilePathText) error {
	// The compile errors print on return, and before a panic of the compiler.
	defer func() { printer.CompileErrorsPrint(compileState.CxCompileStateAst) }()
	return parseSourceStrings(compileState, sourceCodeStrings, fileNames)
}

// SourceStringsParseQuiet is SourceStringsParse without printing the errors,
// for the compiler library, which hands them to the CX program (D152).
func SourceStringsParseQuiet(compileState *astbuild.CxCompileState, sourceCodeStrings []string, fileNames []ast.CXSourceFilePathText) error {
	return parseSourceStrings(compileState, sourceCodeStrings, fileNames)
}

// parseSourceStrings is SourceStringsParse without printing the errors, which
// an imported package leaves to the program that imports it.
func parseSourceStrings(compileState *astbuild.CxCompileState, sourceCodeStrings []string, fileNames []ast.CXSourceFilePathText) error {
	compileState.CxCompileStateAst.CxIrState.CxIrStateMngGrowBoundary(compileState.CxCompileStateAst.ProgramStderrWriterOf())
	sourceCodeStrings, fileNames = sourcesWithPackageClause(compileState.CxCompileStateAst, sourceCodeStrings, fileNames)
	// A compile-time #if keeps one branch before anything reads the source.
	sourceCodeStrings, resolved := compileTimeIfExpand(compileState.CxCompileStateAst, sourceCodeStrings, fileNames)
	if !resolved {
		return ErrCompilation
	}
	// The const declarations are read in the form the grammar takes, #683.
	expanded := make([]string, len(sourceCodeStrings))
	for i, source := range sourceCodeStrings {
		expanded[i] = constDeclarationsExpand(source)
	}
	sourceCodeStrings = expanded

	/*
		We need to traverse the elements by hierarchy first add all the
		packages and structs at the same time then add globals, as these
		can be of a custom type (and it could be imported) the signatures
		of functions and methods are added in the partialparsing.y pass
	*/
	// The globals of the imports, which Preliminarystage compiles, come first.
	deferredFrom := len(compileState.CxCompileStateAst.CxIrState.CxIrStateGlobalsDeferred)
	parseErrors := 0
	var packages []*ast.CXPackage
	if len(sourceCodeStrings) > 0 {
		parseErrors, packages = CxPreliminaryPassExecuteFon(compileState, sourceCodeStrings, fileNames)
	}

	compileState.CxCompileStateAst.CxIrState.CxIrStateMngGrowBoundary(compileState.CxCompileStateAst.ProgramStderrWriterOf())

	// A syntax error leaves the declarations incomplete. After other errors the
	// bodies are compiled too, and report each error pass one found once.
	if parseErrors > 0 {
		compileState.CxCompileStateAst.CxIrState.CxIrStateGlobalsDeferred = compileState.CxCompileStateAst.CxIrState.CxIrStateGlobalsDeferred[:deferredFrom]
		return ErrCompilation
	}
	for _, pkg := range packages {
		astbuild.PackageRedeclarationCheck(compileState.CxCompileStateAst, pkg)
		astbuild.ImportScopedCheck(compileState, pkg)
	}
	astbuild.StructSizesResolve(compileState, packages)
	/*
		Adding global variables `OsArgs` to the `os` (operating system)
		package.
	*/
	if osPkg, err := compileState.CxCompileStateAst.PackageGet(compileState.CxCompileStateAst.CxIrState.CxIrStateNameOs); err == nil {
		if _, err := osPkg.GlobalGet(compileState.CxCompileStateAst, compileState.CxCompileStateAst.CxIrState.CxIrStateNameOsArgs); err != nil {
			_, arg0 := ast.ArgumentMake(compileState.CxCompileStateAst, compileState.CxCompileStateAst.CxIrState.CxIrStateNameOsArgs, ast.SourceFileGidNil, -1)
			arg0.TypeSet(valuetypes.CxTypeCodeUndefined)
			arg0.Package = ast.CXPackageIndex(osPkg.Index)

			_, arg1 := ast.ArgumentMake(compileState.CxCompileStateAst, compileState.CxCompileStateAst.CxIrState.CxIrStateNameOsArgs, ast.SourceFileGidNil, -1)
			arg1.TypeSet(valuetypes.CxTypeCodeText)
			arg1 = astbuild.DeclarationSpecifiers(arg1, []valuetypes.CxMemoryAddress{0}, opcodetable.DeclarationBasic)
			arg1 = astbuild.DeclarationSpecifiers(arg1, []valuetypes.CxMemoryAddress{0}, opcodetable.DeclarationSlice)
			astbuild.GlobalInPackageDeclare(compileState, osPkg, arg0, arg1, nil, false)
		}
	}

	hostAbiGlobalsDeclare(compileState, packages)
	globalsDeferredInfer(compileState, sourceCodeStrings, fileNames, deferredFrom)
	// The body pass meets the errors of the values of deferred globals again.
	compileState.CxCompileStateAst.CxIrState.CompileErrorList.CompileErrorListPreliminary = len(compileState.CxCompileStateAst.CxIrState.CompileErrorList.CompileErrorListRecords)

	compileHost := &compileState.CxCompileStateAst.CxIrState.CxIrStateCompileHost
	compileHost.StageBegin("4. passtwo")

	/*
	 The pass two of parsing that generates the actual output.
	*/

	for i, source := range sourceCodeStrings {
		compileState.CxCompileStateAst.CxIrState.CxIrStateMngGrowBoundary(compileState.CxCompileStateAst.ProgramStderrWriterOf())

		/*
			Because of an unknown reason, sometimes some CX programs
			throw an error related to a premature EOF (particularly in Windows).
			Adding a newline character solves this.
		*/

		source = source + "\n"

		// Each file selects its package with its package clause.
		compileState.CxCompileStateAst.CurrentPackage = -1
		compileState.CxCompileStateLineSourceIndex = 1

		b := bytes.NewBufferString(source)

		compileState.CxCompileStateFile = ast.SourceFileGidNil
		if len(fileNames) > 0 {
			compileState.CxCompileStateFile = compileState.CxCompileStateAst.CXProgramSourceFileIntern(fileNames[i])
		}

		compileHost.StageBegin(ast.CompileStageText(compileState.CxCompileStateAst.CXProgramSourceFileText(compileState.CxCompileStateFile)))

		astbuild.ImportScopedDirectivesRead(compileState, compileState.CxCompileStateFile, b.Bytes())
		parseErrors += CxFullSourcePassExecuteFon(compileState, b)

		compileHost.StageEnd(ast.CompileStageText(compileState.CxCompileStateAst.CXProgramSourceFileText(compileState.CxCompileStateFile)))
	}

	compileHost.StageEnd("4. passtwo")
	astbuild.AffordanceLiteralsResolve(compileState.CxCompileStateAst)
	compileState.CxCompileStateAst.CxIrState.CxIrStateMngGrowBoundary(compileState.CxCompileStateAst.ProgramStderrWriterOf())

	if compileState.CxCompileStateAst.CxIrState.CompileErrorList.CompileErrorListFailed || parseErrors > 0 {
		return ErrCompilation
	}
	return nil
}

// sourcesWithPackageClause records an error at line 1 of each file that does
// not start with a package clause and returns the other files. Go does not
// parse such a file further, and its declarations would have no package.
func sourcesWithPackageClause(prgrm *ast.CXProgram, sources []string, names []ast.CXSourceFilePathText) ([]string, []ast.CXSourceFilePathText) {
	var keptSources []string
	var keptNames []ast.CXSourceFilePathText
	for i, source := range sources {
		if sourceHasPackageClause(source) {
			if keptSources != nil {
				keptSources = append(keptSources, source)
				if len(names) > i {
					keptNames = append(keptNames, names[i])
				}
			}
			continue
		}
		if keptSources == nil {
			keptSources = append(make([]string, 0, len(sources)), sources[:i]...)
			keptNames = append(make([]ast.CXSourceFilePathText, 0, len(names)), names[:min(i, len(names))]...)
		}
		file := ast.SourceFileGidNil
		if len(names) > i {
			file = prgrm.CXProgramSourceFileIntern(names[i])
		}
		prgrm.CXProgramCompileErrorAddPosition(ast.CompileErrorCodeNoPackageDefined, file, 1, 1, ast.CompileErrorOperands{})
	}
	if keptSources == nil {
		return sources, names
	}
	return keptSources, keptNames
}

// sourceHasPackageClause reports whether the first token of source after
// white space and comments is the keyword package.
func sourceHasPackageClause(source string) bool {
	for {
		trimmed := strings.TrimLeft(source, " \t\r\n\ufeff")
		switch {
		case strings.HasPrefix(trimmed, "//"):
			end := strings.IndexByte(trimmed, '\n')
			if end < 0 {
				return false
			}
			source = trimmed[end:]
		case strings.HasPrefix(trimmed, "/*"):
			end := strings.Index(trimmed[2:], "*/")
			if end < 0 {
				return false
			}
			source = trimmed[end+4:]
		default:
			rest, found := strings.CutPrefix(trimmed, "package")
			return found && rest != "" && !sourceIdentByte(rest[0])
		}
	}
}

func sourceIdentByte(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}
