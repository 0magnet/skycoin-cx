package repl

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/skycoin/skycoin-cx/t0-cx-runtime-buildversion"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"            // thin: only ProgramMemoryRelease, SourceFileGidNil; no depth gain
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-interpreter" // thin: only RunCompiled; no depth gain
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-printer"     // thin: only CompileErrorsPrint, RuntimeErrorPrint; no depth gain
	core "github.com/skycoin/skycoin-cx/t5-cx-library-core"   // thin: only CxAbiCxIrRunStateStartFon; no depth gain
	"github.com/skycoin/skycoin-cx/t6-cx-library-registry"    // thin: only MakeProgram, RegisterPackages; no depth gain

	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild" // thin: only CxCompileState; no depth gain
	"github.com/skycoin/skycoin-cx/t6-cx-compiler-parsing"  // thin: only SourceStringsParse, SysInitFunctionAdd, ErrCompilation; could move SysInitFunctionAdd to t4-cx-compiler-astbuild
)

// TargetFunctionName is the function a line typed at the REPL is added to.
// VIOLATION: state outside State. Owner: t7-cx-tools-repl; moves to ReplMng in phase 2.
var TargetFunctionName ast.CXNameText

// programReset makes a fresh program for the next evaluation, keeping the
// --debug-go-stack setting of the one before.
func programReset(compileState *astbuild.CxCompileState, debugGoStack bool) {
	// VIOLATION: init chaining. Init 7-8 again, a fresh program on REPL reset.
	// OBJMODEL: state.CXProgramMng.CXProgramAllocateFon(), phase 4 #371.
	// Also state.CXProgramMng.CXProgramReleaseFon(gid), phase 4 #371. Site S0001 S0002.
	compileHost, compileTarget := compileState.CxCompileStateAst.CxIrState.CxIrStateCompileHost, compileState.CxCompileStateAst.CxIrState.CxIrStateCompileTarget
	*compileState = *astbuild.CxCompileStateMakeFof(registry.CxAstWithoutPackagesMakeFof(), compileState.CxCompileStateConstants)
	registry.PackagesRegister(compileState.CxCompileStateAst)
	compileState.CxCompileStateAst.ProgramDebugGoStack = debugGoStack
	compileState.CxCompileStateAst.CxIrState.CxIrStateCompileHost, compileState.CxCompileStateAst.CxIrState.CxIrStateCompileTarget = compileHost, compileTarget
}

// programEvaluate compiles sources, named by sourceNames, as one CX program
// and runs it, or prints its syntax tree when printTree is set. It returns
// what the program printed, or the error, and whether it compiled and ran
// without an error. A runtime error is in the output and ends nothing more.
func programEvaluate(compileState *astbuild.CxCompileState, sources []string, sourceNames []ast.CXSourceFilePathText, printTree bool) (outputText string, succeeded bool) {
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

	programReset(compileState, debugGoStack)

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
		programReset(compileState, debugGoStack)
		return parseError.Error(), false
	}

	compileState.CxCompileStateAst.CxIrState.CxIrStateMngGrowBoundary(compileState.CxCompileStateAst.ProgramStderrWriterOf())
	compileState.CxCompileStateAst.CxIrState.StringPool.StringPoolFreeze()
	succeeded = true
	if printTree {
		compileState.CxCompileStateAst.ProgramPrint()
	} else {
		core.CxAbiCxIrRunStateStartFon(compileState.CxCompileStateAst)
		err = interpreter.RunCompiled(compileState.CxCompileStateAst, 0, nil)
		if compileState.CxCompileStateAst.ProgramRun.CxIrRunExitCalled {
			// os.CxIrRunExitFon in the REPL also ends the REPL.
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
	// OBJMODEL: state.CXProgramMng.CXProgramAllocateFon(), phase 4 #371.
	// Also state.CXProgramMng.CXProgramReleaseFon(gid), phase 4 #371. Site S0007 S0008.
	compileState.CxCompileStateAst.ProgramFilesClose()
	ast.ProgramMemoryRelease(compileState.CxCompileStateAst)
	programReset(compileState, debugGoStack)
	return outputText, succeeded
}

// programEvaluateTimed is programEvaluate that gives up after 20 seconds.
func programEvaluateTimed(compileState *astbuild.CxCompileState, sources []string, sourceNames []ast.CXSourceFilePathText, printTree bool) (string, bool) {
	debugGoStack := compileState.CxCompileStateAst.ProgramDebugGoStack
	runtime.GOMAXPROCS(2)
	type evaluation struct {
		outputText string
		succeeded  bool
	}
	ch := make(chan evaluation, 1)

	go func() {
		outputText, succeeded := programEvaluate(compileState, sources, sourceNames, printTree)
		ch <- evaluation{outputText, succeeded}
	}()

	timer := time.NewTimer(20 * time.Second)
	defer timer.Stop()

	select {
	case finishedEvaluation := <-ch:
		return finishedEvaluation.outputText, finishedEvaluation.succeeded
	case <-timer.C:
		// VIOLATION: init chaining. Init 7-8 again, a fresh program on REPL reset.
		// OBJMODEL: state.CXProgramMng.CXProgramAllocateFon(), phase 4 #371.
		// Also state.CXProgramMng.CXProgramReleaseFon(gid), phase 4 #371. Site S0009 S0010.
		programReset(compileState, debugGoStack)
		return "Timed out.", false
	}
}

// CxSourceInReplExecuteFon runs code as a CX program and returns its output. The caller must
// first run the init in CommandWithArgumentsExecuteFon of t8-cx-command-cx: the constant table, CxAstWithoutPackagesMakeFof, PackagesRegister.
func CxSourceInReplExecuteFon(compileState *astbuild.CxCompileState, code string) string {
	outputText, _ := programEvaluateTimed(compileState, []string{code}, []ast.CXSourceFilePathText{""}, false)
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
		printPrompt()

		inp, ok := readline(fi)
		for ok && sessionInputBraceDepth(inp) > 0 {
			fmt.Printf("... ")
			var more string
			if more, ok = readline(fi); ok {
				inp += "\n" + more
			}
		}
		if !ok {
			if TargetFunctionName != "" {
				TargetFunctionName = ""
				continue
			}

			fmt.Printf("\nBye!\n")
			break
		}
		fmt.Print(session.sessionInputRun(compileState, inp))
	}
}

func printPrompt() {
	if TargetFunctionName != "" {
		fmt.Println(fmt.Sprintf(":func %s {...", TargetFunctionName))
		fmt.Printf("\t* ")
	} else {
		fmt.Printf("* ")
	}
}

// ----------------------------------------------------------------
//                     Utility functions

func readline(fi *bufio.Reader) (string, bool) {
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
