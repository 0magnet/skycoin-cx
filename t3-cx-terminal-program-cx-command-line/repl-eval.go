package cx

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"time"

	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"                                  // thin: only ProgramMemoryRelease, SourceFileGidNil; no depth gain
	registry "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-registration-of-all-packages"            // thin: only MakeProgram, RegisterPackages; no depth gain
	minimumpackages "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-registration-of-minimum-packages" // thin: only CxAbiCxIrRunStateStartFon; no depth gain
	printer "github.com/skycoin/skycoin-cx/t2-cx-runtime-program-error-printer"                             // thin: only CompileErrorsPrint, RuntimeErrorPrint; no depth gain
	interpreter "github.com/skycoin/skycoin-cx/t2-cx-runtime-syntax-tree-interpreter"                       // thin: only RunCompiled; no depth gain
	buildversion "github.com/skycoin/skycoin-cx/t3-cx-terminal-program-cx-version-text"

	parsing "github.com/skycoin/skycoin-cx/t2-cx-compiler-source-to-syntax-tree" // thin: only SourceStringsParse, SysInitFunctionAdd, ErrCompilation; could move SysInitFunctionAdd to t2-cx-compiler-syntax-tree-builder
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"  // thin: only CxCompileState; no depth gain
)

// ReplTargetFunctionName is the function a line typed at the REPL is added to.
// VIOLATION: state outside State. Owner: t3-cx-terminal-program-cx-command-line; moves to ReplMng in phase 2.
var ReplTargetFunctionName ast.CXNameText

// replProgramReset makes a fresh program for the next evaluation, keeping the
// --debug-go-stack setting of the one before.
func replProgramReset(compileState *astbuild.CxCompileState, debugGoStack bool) {
	// VIOLATION: init chaining. Init 7-8 again, a fresh program on REPL reset.
	// OBJMODEL: state.CXProgramMng.CXProgramCreate(), phase 4 #371.
	// Also state.CXProgramMng.CXProgramRemove(gid), phase 4 #371. Site S0001 S0002.
	compileHost, compileTarget := compileState.CxCompileStateAst.CxIrState.CxIrStateCompileHost, compileState.CxCompileStateAst.CxIrState.CxIrStateCompileTarget
	*compileState = *astbuild.CxCompileStateMakeFof(registry.CxAstWithoutPackagesMakeFof(), compileState.CxCompileStateConstants)
	registry.PackagesRegister(compileState.CxCompileStateAst)
	compileState.CxCompileStateAst.ProgramDebugGoStack = debugGoStack
	compileState.CxCompileStateAst.CxIrState.CxIrStateCompileHost, compileState.CxCompileStateAst.CxIrState.CxIrStateCompileTarget = compileHost, compileTarget
}

// replProgramEvaluate compiles sources, named by sourceNames, as one CX program
// and runs it, or prints its syntax tree when printTree is set. It returns
// what the program printed, or the error, and whether it compiled and ran
// without an error. A runtime error is in the output and ends nothing more.
func replProgramEvaluate(compileState *astbuild.CxCompileState, sources []string, sourceNames []ast.CXSourceFilePathText, printTree bool) (outputText string, succeeded bool) {
	debugGoStack := compileState.CxCompileStateAst.ProgramDebugGoStack

	// storing strings sent to standard output
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		return fmt.Sprintf("%s", err), false
	}
	// Drain the pipe while the program runs, or output larger than the
	// pipe buffer blocks it.
	outC := make(chan string, 1)
	go func() {
		var buf bytes.Buffer
		io.Copy(&buf, r)
		r.Close()
		outC <- buf.String()
	}()
	os.Stdout = w

	restored := false
	restore := func() string {
		if restored {
			return ""
		}
		restored = true
		w.Close()
		os.Stdout = old // restoring the real stdout
		return <-outC
	}

	defer func() {
		if r := recover(); r != nil {
			printer.CompileErrorsPrint(compileState.CxCompileStateAst)
			restore()
			outputText, succeeded = fmt.Sprintf("%v", r), false
		}
	}()

	replProgramReset(compileState, debugGoStack)

	parseError := parsing.SourceStringsParse(compileState, sources, sourceNames)
	if parseError == nil {
		parseError = parsing.SysInitFunctionAdd(compileState)
	}
	// SysInitFunctionAdd records initialization cycles and global type errors (#519).
	if parseError == nil && compileState.CxCompileStateAst.CxIrState.CompileErrorList.CompileErrorListFailed {
		parseError = parsing.ErrCompilation
	}
	printer.CompileErrorsPrint(compileState.CxCompileStateAst)
	if parseError != nil {
		restore()
		replProgramReset(compileState, debugGoStack)
		return parseError.Error(), false
	}

	compileState.CxCompileStateAst.CXProgramCompileEndFon()
	succeeded = true
	if printTree {
		compileState.CxCompileStateAst.ProgramPrint()
	} else {
		minimumpackages.CxAbiCxIrRunStateStartFon(compileState.CxCompileStateAst)
		err = interpreter.RunCompiled(compileState.CxCompileStateAst, 0, nil)
		if compileState.CxCompileStateAst.ProgramRun.CxIrRunExitCalled {
			// os.ProgramExitWithCode in the REPL also ends the REPL.
			fmt.Print(restore())
			os.Exit(int(compileState.CxCompileStateAst.ProgramRun.CxIrRunExitCode))
		}
		if compileState.CxCompileStateAst.ProgramRun.CxIrRunRuntimeError.RuntimeErrorRecordRaised {
			printer.RuntimeErrorPrint(compileState.CxCompileStateAst)
			succeeded = false
		}
	}
	outputText = restore()
	if !succeeded && !strings.HasSuffix(outputText, "\n") {
		outputText += "\n"
	}
	if err != nil {
		outputText, succeeded = fmt.Sprintf("%s", err), false
	}

	// VIOLATION: init chaining. Init 7-8 again, a fresh program on REPL reset.
	// OBJMODEL: state.CXProgramMng.CXProgramCreate(), phase 4 #371.
	// Also state.CXProgramMng.CXProgramRemove(gid), phase 4 #371. Site S0007 S0008.
	compileState.CxCompileStateAst.ProgramFilesClose()
	ast.ProgramMemoryRelease(compileState.CxCompileStateAst)
	replProgramReset(compileState, debugGoStack)
	return outputText, succeeded
}

// replProgramEvaluateTimed is replProgramEvaluate that gives up after 20 seconds.
func replProgramEvaluateTimed(compileState *astbuild.CxCompileState, sources []string, sourceNames []ast.CXSourceFilePathText, printTree bool) (string, bool) {
	debugGoStack := compileState.CxCompileStateAst.ProgramDebugGoStack
	runtime.GOMAXPROCS(2)
	type evaluation struct {
		outputText string
		succeeded  bool
	}
	ch := make(chan evaluation, 1)

	go func() {
		outputText, succeeded := replProgramEvaluate(compileState, sources, sourceNames, printTree)
		ch <- evaluation{outputText, succeeded}
	}()

	timer := time.NewTimer(20 * time.Second)
	defer timer.Stop()

	select {
	case finishedEvaluation := <-ch:
		return finishedEvaluation.outputText, finishedEvaluation.succeeded
	case <-timer.C:
		// VIOLATION: init chaining. Init 7-8 again, a fresh program on REPL reset.
		// OBJMODEL: state.CXProgramMng.CXProgramCreate(), phase 4 #371.
		// Also state.CXProgramMng.CXProgramRemove(gid), phase 4 #371. Site S0009 S0010.
		replProgramReset(compileState, debugGoStack)
		return "Timed out.", false
	}
}

// cxSourceInReplExecuteFon runs code as a CX program and returns its output. The caller must
// first run the init in CommandWithArgumentsExecuteFon of t3-cx-terminal-program-cx-command-line: the constant table, CxAstWithoutPackagesMakeFof, PackagesRegister.
func cxSourceInReplExecuteFon(compileState *astbuild.CxCompileState, code string) string {
	outputText, _ := replProgramEvaluateTimed(compileState, []string{code}, []ast.CXSourceFilePathText{""}, false)
	return outputText
}

// StandardInputInReplExecuteFon reads CX from stdin, a line or a block with open braces at a time,
// and adds it to the session, see sessionInputRun.
func StandardInputInReplExecuteFon(compileState *astbuild.CxCompileState) {
	fmt.Println("CX", buildversion.CxVersionReadFof())
	fmt.Println("More information about CX is available at https://github.com/skycoin/skycoin-cx")

	fi := bufio.NewReader(os.Stdin)
	compileState.CxCompileStateAst.ProgramStdinInit(fi)
	session := sessionStart()

	for {
		replPromptPrint()

		inp, ok := replLineRead(fi)
		for ok && sessionInputBraceDepth(inp) > 0 {
			fmt.Printf("... ")
			var more string
			if more, ok = replLineRead(fi); ok {
				inp += "\n" + more
			}
		}
		if !ok {
			if ReplTargetFunctionName != "" {
				ReplTargetFunctionName = ""
				continue
			}

			fmt.Printf("\nBye!\n")
			break
		}
		fmt.Print(session.sessionInputRun(compileState, inp))
	}
}

func replPromptPrint() {
	if ReplTargetFunctionName != "" {
		fmt.Println(fmt.Sprintf(":func %s {...", ReplTargetFunctionName))
		fmt.Printf("\t* ")
	} else {
		fmt.Printf("* ")
	}
}

// ----------------------------------------------------------------
//                     Utility functions

func replLineRead(fi *bufio.Reader) (string, bool) {
	s, err := fi.ReadString('\n')

	s = strings.Replace(s, "\n", "", -1)
	s = strings.Replace(s, "\r", "", -1)

	// A Ctrl+D in the line ends the input.
	if strings.ContainsRune(s, rune(4)) {
		return "", false
	}
	// The last line of piped input may have no newline.
	if err != nil && (err != io.EOF || s == "") {
		return "", false
	}

	return s, true
}
