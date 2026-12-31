package cx

import (
	"fmt"
	"io"
	"os"
	"strings"

	filelog "github.com/skycoin/skycoin-cx/t0-cx-operating-system-access-files-with-call-log"
	hostpath "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-validated-host-paths"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"

	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	profiling "github.com/skycoin/skycoin-cx/t1-cx-operating-system-access-cpu-and-memory-profile-files"
	registry "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-registration-of-all-packages" // thin: only MakeProgram, RegisterPackages; no depth gain
	fullparsing "github.com/skycoin/skycoin-cx/t2-cx-compiler-function-bodies-parser"            // thin: only Tokenize; no depth gain
	parsing "github.com/skycoin/skycoin-cx/t2-cx-compiler-source-to-syntax-tree"                 // thin: only AddInitFunction, ErrCompilation, ParseSourceStrings; no depth gain
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
	printer "github.com/skycoin/skycoin-cx/t2-cx-runtime-program-error-printer"
	embedding "github.com/skycoin/skycoin-cx/t3-cx-terminal-program-compiler-inside-go-program"
)

// parseProgram compiles the source files as parseProgramCode does and ends
// the process when they do not compile.
func parseProgram(compileState *astbuild.CxCompileState, options cxCmdFlags, fileNames []ast.CXSourceFilePathText, sourceCode []*os.File) bool {
	run, code := parseProgramCode(compileState, options, fileNames, sourceCode, nil)
	if !run {
		profiling.CleanupAndExit(code)
	}
	return run
}

// parseProgramCode compiles the source files into the program of compileState. It reports
// false with the exit code when they do not compile. host is nil for the cx
// command.
func parseProgramCode(compileState *astbuild.CxCompileState, options cxCmdFlags, fileNames []ast.CXSourceFilePathText, sourceCode []*os.File, host *SourceFilesExecuteOptions) (run bool, code int) {
	stderr := programRunStderrWriterOf(host)
	stopCPUProfile, err := profiling.CPUProfileStart("parse", profiling.DebugProfileRate)
	if err != nil {
		fmt.Fprintln(stderr, err)
		stopCPUProfile = func() error { return nil }
	}
	defer func() {
		if err := stopCPUProfile(); err != nil {
			fmt.Fprintln(stderr, err)
		}
	}()

	if profiling.DebugProfile {
		defer func() {
			if err := profiling.DumpMemProfile("parse"); err != nil {
				fmt.Fprintln(stderr, err)
			}
		}()
	}

	profiling.ProfileStart("parse")
	defer profiling.ProfileStop("parse")
	defer func() { printer.CompileErrorsPrint(compileState.CxCompileStateAst) }()

	if compileState.CxCompileStateAst == nil {
		// OBJMODEL: state.CXProgramMng.CXProgramCreate(), phase 4 #371.
		// Also state.CXProgramMng.CXProgramRemove(gid), phase 4 #371. Site S0056 S0057.
		compileState.CxCompileStateAst = registry.CxAstWithoutPackagesMakeFof()
		registry.PackagesRegister(compileState.CxCompileStateAst)
	}

	sources := make([]string, len(sourceCode))
	for i, file := range sourceCode {
		source, err := io.ReadAll(file)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return false, valuetypes.CXCompilationError
		}
		sources[i] = string(source)
	}

	if host != nil && host.SourceFilesExecuteOptionsSourceText != "" {
		fileNames, sources = []ast.CXSourceFilePathText{programRunSourceName}, []string{host.SourceFilesExecuteOptionsSourceText}
	}

	// Setting what function to start in if using the REPL.
	ReplTargetFunctionName = opcodetable.MainFunction
	cxSourceFilesOfReplSetFon(fileNames, sources)

	if err := compileSourceStrings(compileState, fileNames, sources); err != nil {
		if err != parsing.ErrCompilation {
			fmt.Fprintln(programRunStdoutWriterOf(host), "error:", err)
		}
		return false, valuetypes.CXCompilationError
	}

	return true, valuetypes.CXSuccess
}

// sourceFilesCompileNames returns the name the compiler gives each source
// file, its host path as the command line or a directory listing gave it.
func sourceFilesCompileNames(sourceFiles []hostpath.SourceFile) []ast.CXSourceFilePathText {
	fileNames := make([]ast.CXSourceFilePathText, len(sourceFiles))
	for index, sourceFile := range sourceFiles {
		fileNames[index] = ast.CXSourceFilePathText(sourceFile.HostPathTextReadFof())
	}
	return fileNames
}

// compileSourceStrings compiles sources, named by fileNames, into the program of compileState
// with its *init. The cx command and the tests compile through it (#516).
func compileSourceStrings(compileState *astbuild.CxCompileState, fileNames []ast.CXSourceFilePathText, sources []string) error {
	embedding.CompilerStateReset(compileState)
	// The compile errors print on return, and before a panic of the compiler.
	defer func() { printer.CompileErrorsPrint(compileState.CxCompileStateAst) }()
	parseError := parsing.SourceStringsParseQuiet(compileState, sources, fileNames)
	if embedding.SyntaxErrorsReported(compileState.CxCompileStateAst, parseError) {
		return parseError
	}

	// Checking if a main package exists. If not, create and add it to `AST`.
	if _, err := compileState.CxCompileStateAst.FunctionGet(compileState.CxCompileStateAst.CxIrState.CxIrStateNameMain, compileState.CxCompileStateAst.CxIrState.CxIrStateNameMain); err != nil {
		embedding.MainPackageAdd(compileState)
	}

	// *init initializes the globals. It compiles after errors in the function
	// bodies too, to report the errors of the global initializers.
	if err := parsing.SysInitFunctionAdd(compileState); err != nil && parseError == nil {
		return fmt.Errorf("initializing *init: %w", err)
	}

	compileState.CxCompileStateLineSourceIndex = 0

	if parseError != nil || compileState.CxCompileStateAst.CxIrState.CompileErrorList.CompileErrorListFailed {
		return parsing.ErrCompilation
	}
	return nil
}

// optionTokenize checks if the user wants to use CX to generate the lexer tokens
func printTokenize(compileState *astbuild.CxCompileState, options cxCmdFlags, sourceFiles []hostpath.SourceFile, stdout io.Writer) {
	var r *os.File
	w := stdout
	var err error
	var lines []string
	var sourceFilePathText ast.CXSourceFilePathText

	if len(sourceFiles) == 0 {
		r = os.Stdin
	} else {
		sourceFile := sourceFiles[0]
		sourceFilePathText = ast.CXSourceFilePathText(sourceFile.HostPathTextReadFof())
		if len(sourceFiles) > 1 {
			fmt.Fprintln(os.Stderr, "Multiple source files detected. Ignoring all except", sourceFilePathText)
		}
		r, err = filelog.HostFileWithReadAccessOpenFon(sourceFile)
		if err != nil {
			fmt.Fprintln(os.Stderr, "ProgramError reading:", sourceFilePathText, err)
			return
		}
		defer r.Close()

		bytesRead, err := os.ReadFile(sourceFile.HostPathTextReadFof())
		if err != nil {
			fmt.Fprintln(os.Stderr, "ProgramError reading:", sourceFilePathText, err)
			return
		}

		file_content := string(bytesRead)
		lines = strings.Split(file_content, "\n")
	}

	if options.lexerOutput != "" {
		tokenPath, err := hostpath.HostPathMakeFof(options.lexerOutput)
		if err != nil {
			fmt.Fprintln(os.Stderr, "ProgramError writing:", options.lexerOutput, err)
			return
		}
		tokenFile, err := filelog.HostFileCreateFon(tokenPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, "ProgramError writing:", options.lexerOutput, err)
			return
		}
		defer tokenFile.Close()
		w = tokenFile
	}

	fullparsing.CxSourceTokensWriteFon(compileState, r, w, lines, sourceFilePathText)
}

// printProgramAST prints the program, or starts the REPL without source
// files, and returns the exit code.
func printProgramAST(compileState *astbuild.CxCompileState, options cxCmdFlags, cxArgs []string, sourceCode []*os.File) int {
	profiling.ProfileStart("run")
	defer profiling.ProfileStop("run")

	if options.replMode || len(sourceCode) == 0 {
		StandardInputInReplExecuteFon(compileState)
		return valuetypes.CXSuccess
	}

	// Print CX program.
	compileState.CxCompileStateAst.ProgramPrint()

	if compileState.CxCompileStateAst.ProgramRun.CxIrRunAssertFailed {
		return valuetypes.CXAssert
	}
	return valuetypes.CXSuccess
}

// WorkspaceSourceDirectory is the src directory of the workspace that imports
// resolve under, from --cxpath, else CXPATH, else cx/ in the home directory.
// It returns an error when none is known, as on js/wasm without HOME.
func WorkspaceSourceDirectory(options cxCmdFlags) (hostpath.HostPath, error) {
	workspaceRoot, err := hostpath.WorkspaceRootResolve(options.cxpath, os.Getenv("CXPATH"), cxPathHomeDirectory)
	if err != nil {
		return hostpath.HostPath{}, err
	}
	return workspaceRoot.SourceDirectoryJoin()
}

// cxPathHomeDirectory is the home directory of the user, $HOME on Unix and
// %USERPROFILE% on Windows. os/user would need cgo for the same answer.
var cxPathHomeDirectory = os.UserHomeDir
