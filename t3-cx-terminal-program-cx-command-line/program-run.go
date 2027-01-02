package cx

import (
	"context"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"sync"

	syspackages "github.com/skycoin/skycoin-cx/t0-cx-compiler-built-in-package-names"
	filelog "github.com/skycoin/skycoin-cx/t0-cx-operating-system-access-files-with-call-log"
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"
	hostpath "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-validated-host-paths"
	sandboxfiles "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t2-cx-operating-system-access-file-system-on-disk-or-in-browser"
	assert "github.com/skycoin/skycoin-cx/t0-cx-runtime-invariant-asserts"
	output "github.com/skycoin/skycoin-cx/t0-cx-runtime-program-output-writer"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	profiling "github.com/skycoin/skycoin-cx/t1-cx-operating-system-access-cpu-and-memory-profile-files"
	runstate "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-state-outside-memory"
	compileropcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-compiler-opcodes"
	extension "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-go-functions-callable-from-cx"
	registry "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-registration-of-all-packages" // thin: only MakeProgram, RegisterPackages; no depth gain
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
	cxabihostoperatingsystem "github.com/skycoin/skycoin-cx/t2-cx-operating-system-access-abi-command-executor"
	embedding "github.com/skycoin/skycoin-cx/t3-cx-terminal-program-compiler-inside-go-program"
	compilehost "github.com/skycoin/skycoin-cx/t3-cx-terminal-program-source-files-read-for-compiler"
	programrun "github.com/skycoin/skycoin-cx/t3-cx-terminal-program-virtual-machine-or-interpreter-choice"
)

// CommandExecuteFon runs the cx command with the arguments of the process.
func CommandExecuteFon() {
	CommandWithArgumentsExecuteFon(os.Args[1:])
}

// CommandWithLibrariesExecuteFon registers the libraries of binding modules and then runs
// the cx command as Main does, so a main package of any module builds a cx
// that calls them, see docs/Wrappinggolanglibraries.md.
func CommandWithLibrariesExecuteFon(libraries ...extension.RegisteredLibraryDefinition) {
	for _, library := range libraries {
		if err := extension.LibraryRegisterFon(library); err != nil {
			fmt.Fprintf(os.Stderr, "cx: %s\n", err)
			os.Exit(valuetypes.CXInternalError)
		}
	}
	CommandExecuteFon()
}

// CommandWithArgumentsExecuteFon runs the cx command tree of RootCommand with args. A run that fails
// ends the process with its exit code.
func CommandWithArgumentsExecuteFon(args []string) {
	libraryBuiltInRegister()
	commandRun(RootCommand(), args)
}

// programRunStateLock is held while a SourceFilesExecuteFon reads or writes the state
// the flags of cx and some system libraries share in the
// process: the heap and stack flags in
// opcodetable, the opcode and library switches and the library tables. A run
// lets it go once its program is ready to run, unless
// programRunStateShared, which holds it until the run ends.
// VIOLATION: state outside State. Owner: t3-cx-terminal-program-cx-command-line; goes when the flags and the libraries keep their state per program.
var programRunStateLock sync.Mutex

// programRunExtensionTurn holds one value while a program runs that calls
// registered functions of a library with one state per process, which
// ast.ExtensionRunEnds clear. A library of RegisteredLibraryDefinitionProgramsConcurrent keeps its
// state per program, and its programs take no turn.
// VIOLATION: state outside State. Owner: t3-cx-terminal-program-cx-command-line; goes when the registered libraries keep their state per program.
var programRunExtensionTurn = make(chan struct{}, 1)

// SourceFilesExecuteFon compiles and runs the source files of args, which take the
// flags of cx, inside the calling process, and returns the exit code cx would
// end with. Unlike cx it does not lock the OS thread, set GOMAXPROCS, take
// the terminal, profile or start the REPL, and os.ProgramExitWithCode in the program ends
// only the program.
//
// SourceFilesExecuteFon may be called from several goroutines at once. The compiles
// take turns. The runs of programs go on at the same time, each with its own
// open files, file log, sockets, arguments, input, screen and library objects,
// see docs/RunState.md. A program that uses the compiler, cxshell or graphics
// library, or files in localstorage, runs
// alone, so no other program starts before it ends. Programs that call
// registered functions take turns with each other, except those that call only
// libraries of extension.RegisteredLibraryDefinition.LibraryProgramsConcurrent.
// A run in the graphics build is not supported.
func SourceFilesExecuteFon(args []string, options SourceFilesExecuteOptions) int {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	libraryBuiltInRegister()
	programRunStateLock.Lock()
	memoryLimits, fileLogEnabled := programRunMemoryLimitsOf(), filelog.HostFileAccessLogEnabledCheckFof()
	options.programRunStateRelease = sync.OnceFunc(func() {
		programRunMemoryLimitsSet(memoryLimits)
		filelog.HostFileAccessLogEnabledSetFon(fileLogEnabled)
		programRunStateLock.Unlock()
	})
	defer options.programRunStateRelease()
	if stop := options.SourceFilesExecuteOptionsStopContext; stop != nil && stop.Err() != nil {
		// The host stopped the run while it waited for the compiles of others.
		return valuetypes.CXRuntimeStopped
	}
	// parseFlags rewrites args in place.
	return runMain(compileState, append([]string(nil), args...), &options)
}

// programRunStateShared reports whether prgrm calls a system library whose
// state the process shares, so its run holds programRunStateLock to its end.
// Files in localstorage are such state, as each program writes back its whole
// copy of them.
func programRunStateShared(prgrm *ast.CXProgram) bool {
	for library, used := range prgrm.ProgramLibrariesUsed {
		switch library {
		case opcodetable.LibraryCodeNet, opcodetable.LibraryCodeTerminal, opcodetable.LibraryCodeOsproc, opcodetable.LibraryCodeCipher, opcodetable.LibraryCodeReflect, opcodetable.LibraryCodeSerialize, opcodetable.LibraryCodeMeta, opcodetable.LibraryCodeCxir, opcodetable.LibraryCodeClock, opcodetable.LibraryCodeRandom, opcodetable.LibraryCodeHostAbi, opcodetable.LibraryCodeLlmContext, opcodetable.LibraryCodeLlmAsynchronous:
		case opcodetable.LibraryCodeFile:
			if used && prgrm.ProgramRun.CxIrRunFileSystem != nil && prgrm.ProgramRun.CxIrRunFileSystem.FileSystemName() == sandbox.FileAccessLogFileSystemName(sandbox.FileSystemBackingLocalStorage) {
				return true
			}
		default:
			if used {
				return true
			}
		}
	}
	return false
}

// programRunExtensionStart waits for the turn of prgrm when it, or a program
// it compiles, may call registered functions of a library with one state per
// process. It returns what ends the use of the registered libraries, and false
// when the host stopped the run before its turn.
func programRunExtensionStart(prgrm *ast.CXProgram, host *SourceFilesExecuteOptions) (end func(), started bool) {
	turnNeeded := prgrm.ProgramExtensionTurnNeeded || prgrm.ProgramLibrariesUsed[opcodetable.LibraryCodeCompiler]
	if !turnNeeded && !prgrm.ProgramExtensionFunctionUsed {
		return func() {}, true
	}
	programEnd := func() {
		for _, programRunEnd := range ast.ExtensionProgramRunEnds {
			programRunEnd(prgrm)
		}
	}
	if !turnNeeded {
		return programEnd, true
	}
	var stopped <-chan struct{}
	if host != nil && host.SourceFilesExecuteOptionsStopContext != nil {
		stopped = host.SourceFilesExecuteOptionsStopContext.Done()
	}
	previous := prgrm.ProgramRun.CxIrRunState.CxRunStateCodeSet(runstate.CxRunStateCodeLibraryOfOtherRunWait)
	select {
	case programRunExtensionTurn <- struct{}{}:
	case <-stopped:
		prgrm.ProgramRun.CxIrRunState.CxRunStateCodeSet(runstate.CxRunStateCodeEndedStopRequest)
		return nil, false
	}
	prgrm.ProgramRun.CxIrRunState.CxRunStateCodeSet(previous)
	return func() {
		programEnd()
		for _, runEnd := range ast.ExtensionRunEnds {
			runEnd()
		}
		<-programRunExtensionTurn
	}, true
}

// programRunStopWatch stops prgrm when the stop context of host is done, and
// returns what ends the watch.
func programRunStopWatch(prgrm *ast.CXProgram, host *SourceFilesExecuteOptions) func() bool {
	if host == nil || host.SourceFilesExecuteOptionsStopContext == nil {
		return func() bool { return true }
	}
	return context.AfterFunc(host.SourceFilesExecuteOptionsStopContext, prgrm.ProgramStopRequest)
}

// programRunTurnStart waits until the host lets prgrm run and returns what ends its last turn,
// and false when the host stopped the run before its first turn.
func programRunTurnStart(prgrm *ast.CXProgram, host *SourceFilesExecuteOptions) (end func(), started bool) {
	if host == nil || host.SourceFilesExecuteOptionsCxIrRunTurnQueue == nil {
		return func() {}, true
	}
	stop := host.SourceFilesExecuteOptionsStopContext
	if stop == nil {
		stop = context.Background()
	}
	turn := host.SourceFilesExecuteOptionsCxIrRunTurnQueue.CxIrRunTurnMake(&prgrm.ProgramRun.CxIrRunInterruptRequested)
	prgrm.ProgramRun.CxIrRunTurnNextWait = func() bool { return turn.CxIrRunTurnNextWait(stop) }
	return turn.CxIrRunTurnEnd, turn.CxIrRunTurnWait(stop)
}

// programRunHostApply gives prgrm the writers and the osproc runner of host.
// A nil host is the cx command, which keeps the defaults.
func programRunHostApply(prgrm *ast.CXProgram, host *SourceFilesExecuteOptions) {
	if host == nil {
		return
	}
	prgrm.ProgramRun.CxIrRunStdoutWriter = host.SourceFilesExecuteOptionsStdoutWriter
	prgrm.ProgramRun.CxIrRunStderrWriter = host.SourceFilesExecuteOptionsStderrWriter
	prgrm.ProgramRun.CxIrRunOsprocCommandRun = host.SourceFilesExecuteOptionsOsprocCommandRun
	if host.SourceFilesExecuteOptionsSourceText != "" {
		prgrm.CxIrState.CxIrStateCompileHost.CompileHostPackageRead = programRunPackageReadRefuse
	}
	if host.SourceFilesExecuteOptionsStateReader != nil {
		host.SourceFilesExecuteOptionsStateReader.programRunStateReaderStart(&prgrm.ProgramRun.CxIrRunState)
	}
}

// programRunSourceName is the file name of SourceFilesExecuteOptionsSourceText in errors.
const programRunSourceName ast.CXSourceFilePathText = "main.cx"

// programRunSourceMissing reports whether a run has neither source files nor a source text.
func programRunSourceMissing(sourceCode []*os.File, host *SourceFilesExecuteOptions) bool {
	return len(sourceCode) == 0 && (host == nil || host.SourceFilesExecuteOptionsSourceText == "")
}

// programRunPackageReadRefuse is the package reader of a run that reads no file.
func programRunPackageReadRefuse(_ *ast.CXProgram, importPath syspackages.PackageImportPathText) ([]ast.CompileSource, error) {
	return nil, fmt.Errorf("%s: a source text imports no package from a file", importPath)
}

// programRunStdoutWriterOf and programRunStderrWriterOf return where the
// run of host writes before its program exists.
func programRunStdoutWriterOf(host *SourceFilesExecuteOptions) io.Writer {
	if host == nil || host.SourceFilesExecuteOptionsStdoutWriter == nil {
		return os.Stdout
	}
	return host.SourceFilesExecuteOptionsStdoutWriter
}

func programRunStderrWriterOf(host *SourceFilesExecuteOptions) io.Writer {
	if host == nil || host.SourceFilesExecuteOptionsStderrWriter == nil {
		return os.Stderr
	}
	return host.SourceFilesExecuteOptionsStderrWriter
}

// runMain compiles and runs the source files of args, or starts the REPL,
// and returns the exit code. host is nil for the cx command.
func runMain(compileState *astbuild.CxCompileState, args []string, host *SourceFilesExecuteOptions) (code int) {
	// The edge of the compile. runProgramCode is the edge of the run.
	defer assert.RunInvariantCatch(func(failure *assert.RunInvariantFailure) {
		code = int(programrun.RunInvariantFailurePrint(programRunStderrWriterOf(host), failure))
	})
	options, cxArgs, sourceCode, sourceFiles, start, code := runStartCode(compileState, args, host)
	defer func() {
		for _, file := range sourceCode {
			_ = file.Close()
		}
	}()
	if !start {
		return code
	}
	if host != nil && (options.replMode || programRunSourceMissing(sourceCode, host)) {
		fmt.Fprintln(programRunStderrWriterOf(host), "no source files, and the REPL does not run in process")
		return valuetypes.CXCompilationError
	}

	if run, code := parseProgramCode(compileState, options, sourceFilesCompileNames(sourceFiles), sourceCode, host); !run {
		return code
	}

	if options.printAST || checkAST(args) {
		return printProgramAST(compileState, options, cxArgs, sourceCode)
	}

	if options.tokenizeMode {
		printTokenize(compileState, options, sourceFiles, programRunStdoutWriterOf(host))
		return valuetypes.CXSuccess
	}

	//if strings.Contains(args[0], "tokenize") {
	if checktokenizeMode(args) {
		printTokenize(compileState, options, sourceFiles, programRunStdoutWriterOf(host))
		return valuetypes.CXSuccess
	}

	return runProgramCode(compileState, options, cxArgs, sourceCode, host)
}

// runProgram runs the parsed program as runProgramCode does and ends the
// process with its exit code when the run fails.
func runProgram(compileState *astbuild.CxCompileState, options cxCmdFlags, cxArgs []string, sourceCode []*os.File) {
	if code := runProgramCode(compileState, options, cxArgs, sourceCode, nil); code != valuetypes.CXSuccess {
		os.Exit(code)
	}
}

// runProgramCode runs the parsed program, or starts the REPL for the cx
// command, and returns the exit code.
func runProgramCode(compileState *astbuild.CxCompileState, options cxCmdFlags, cxArgs []string, sourceCode []*os.File, host *SourceFilesExecuteOptions) (code int) {
	prgrm := compileState.CxCompileStateAst
	defer assert.RunInvariantCatch(func(failure *assert.RunInvariantFailure) {
		prgrm.ProgramRun.CxIrRunTerminal.ScreenRawSet(false)
		code = int(programrun.RunInvariantFailureEnd(prgrm, failure))
	})
	stderr := programRunStderrWriterOf(host)
	if host != nil && host.SourceFilesExecuteOptionsFileSystem != nil {
		prgrm.ProgramRun.CxIrRunFileSystem = host.SourceFilesExecuteOptionsFileSystem
	} else {
		sandboxRoot, err := hostpath.SandboxRootNew(options.sandbox)
		if err != nil {
			fmt.Fprintf(stderr, "cannot open the sandbox: --sandbox %v\n", err)
			return valuetypes.CXCompilationError
		}
		fileSystem, fileError := sandboxfiles.FileSystemOpen(sandbox.FileSystemBackingName(options.fileSystem), sandboxRoot)
		if fileError != nil {
			fmt.Fprintf(stderr, "cannot open the sandbox: %s\n", fileError.FileErrorText)
			return valuetypes.CXCompilationError
		}
		defer sandboxfiles.FileSystemClose(fileSystem)
		prgrm.ProgramRun.CxIrRunFileSystem = fileSystem
	}
	traceStop, problem := traceStart(prgrm, options.trace)
	if problem != "" {
		fmt.Fprintln(stderr, problem)
		return valuetypes.CXCompilationError
	}
	defer traceStop()
	var decodeExecutor cxabi.CxAbiLlmDecodeExecutor
	var commandHost cxabi.CxAbiHost
	if host != nil {
		decodeExecutor = host.SourceFilesExecuteOptionsDecodeExecutor
		commandHost = host.SourceFilesExecuteOptionsCxAbiHost
	}
	cxAbiHostCommandOutputFileOpen, cxAbiHostCommandOutputFileEnd, problem := cxAbiHostCommandOutputFileStart(prgrm, options, commandHost, decodeExecutor)
	if problem != "" {
		fmt.Fprintln(stderr, problem)
		return valuetypes.CXCompilationError
	}
	programTerminal := &prgrm.ProgramRun.CxIrRunTerminal
	programTerminal.ArgsSet(cxArgs)
	if host == nil {
		prgrm.ProgramStdinInit(os.Stdin)
		programTerminal.ScreenSet(TerminalOsScreenMake())
	} else {
		stdin := host.SourceFilesExecuteOptionsStdinReader
		if stdin == nil {
			stdin = strings.NewReader("")
		}
		prgrm.ProgramStdinInit(stdin)
		programTerminal.ScreenHostSet(host.SourceFilesExecuteOptionsScreen)
	}

	if host == nil {
		if profiling.DebugProfile {
			prgrm.ProgramRun.CxIrRunState.CxRunStateProfileStart(cxabihostoperatingsystem.CxAbiHostOperatingSystemClockMonotonicMakeFof())
			defer runStateProfilePrint(os.Stdout, &prgrm.ProgramRun.CxIrRunState)
		}
		profiling.ProfileStart("run")
		defer profiling.ProfileStop("run")
	}

	executor := ast.CompileTargetExecutorName(options.executor)
	if executor != programrun.ExecutorAuto && executor != programrun.ExecutorOld && executor != programrun.ExecutorVm {
		fmt.Fprintf(stderr, "unknown --executor %q, want auto, old or vm\n", options.executor)
		return valuetypes.CXCompilationError
	}

	if options.replMode || programRunSourceMissing(sourceCode, host) {
		StandardInputInReplExecuteFon(compileState)
		return valuetypes.CXSuccess
	}

	plan := programrun.ExecutorRunPlanBuild(prgrm, executor)
	if host != nil && !programRunStateShared(prgrm) {
		// From here the run reads only prgrm, so other runs may start.
		host.programRunStateRelease()
	}
	// The watch starts here, as a stop also wakes the net library of the plan.
	stopWatchEnd := programRunStopWatch(prgrm, host)
	defer stopWatchEnd()
	extensionEnd, started := programRunExtensionStart(prgrm, host)
	if !started {
		return valuetypes.CXRuntimeStopped
	}
	func() {
		defer extensionEnd()
		if !plan.ExecutorRunPlanEnded {
			turnEnd, turnStarted := programRunTurnStart(prgrm, host)
			defer turnEnd()
			if !turnStarted {
				prgrm.ProgramRun.CxIrRunState.CxRunStateCodeSet(runstate.CxRunStateCodeEndedStopRequest)
				plan.ExecutorRunPlanEnded, plan.ExecutorRunPlanExitCode = true, valuetypes.CXRuntimeStopped
			}
		}
		if !plan.ExecutorRunPlanEnded {
			if problem := cxAbiHostCommandOutputFileOpen(); problem != "" {
				fmt.Fprintln(stderr, problem)
				// ExecutorRunPlanRun still closes what the plan opened.
				plan.ExecutorRunPlanEnded, plan.ExecutorRunPlanExitCode = true, valuetypes.CXCompilationError
			}
		}
		code = int(programrun.ExecutorRunPlanRun(prgrm, &plan, cxArgs))
	}()
	// A program that ends in raw mode leaves its screen as it found it.
	programTerminal.ScreenRawSet(false)
	if plan.ExecutorRunPlanEnded {
		return code
	}
	if problem := cxAbiHostCommandOutputFileEnd(); problem != "" {
		fmt.Fprintln(stderr, problem)
		if code == valuetypes.CXSuccess {
			return valuetypes.CXRuntimeError
		}
	}
	return code
}

// runStart reads the flags and sets up the program state for args as
// runStartCode does, for the cx command, which runs on the main thread for
// the graphics library. It ends the process when the flags are wrong.
func runStart(compileState *astbuild.CxCompileState, args []string) (options cxCmdFlags, cxArgs []string, sourceCode []*os.File, sourceFiles []hostpath.SourceFile, start bool) {
	runtime.LockOSThread()

	runtime.GOMAXPROCS(2)

	options, cxArgs, sourceCode, sourceFiles, start, code := runStartCode(compileState, args, nil)
	if code != valuetypes.CXSuccess {
		os.Exit(code)
	}
	return options, cxArgs, sourceCode, sourceFiles, start
}

// runStartCode reads the flags and sets up the program state for args, the
// part of a run before parsing. It returns false when there is nothing to
// run, with the exit code. host is nil for the cx command.
func runStartCode(compileState *astbuild.CxCompileState, args []string, host *SourceFilesExecuteOptions) (options cxCmdFlags, cxArgs []string, sourceCode []*os.File, sourceFiles []hostpath.SourceFile, start bool, code int) {
	stderr := programRunStderrWriterOf(host)
	options = defaultCmdFlags()

	if code, parsed := parseFlags(&options, args, stderr); !parsed {
		return options, nil, nil, nil, false, code
	}

	/*
		Checking if CXPATH is set, either by setting an environment variable
		 or by setting the `--cxpath` flag.
	*/
	sourceDirectory, cxPathError := WorkspaceSourceDirectory(options)
	if cxPathError != nil {
		fmt.Fprintln(stderr, "cx:", cxPathError)
	}

	/*
		checkHelp checks  for command line argument string "help"
		if exits print help
		$cx help
	*/
	if checkHelp(args) {
		commandHelpPrint()
		return options, nil, nil, nil, false, valuetypes.CXSuccess
	}

	/*
		options.printVersion checks for flags string "version"
		if exits print cx version
		$cx --version
		$cx -v
	*/
	if options.printVersion {
		printVersion(programRunStdoutWriterOf(host))
		return options, nil, nil, nil, false, valuetypes.CXSuccess
	}

	/*
		checkversion checks  for command line argument string "version"
		if exits print version
		$cx version
	*/
	if checkversion(args) {
		printVersion(programRunStdoutWriterOf(host))
		return options, nil, nil, nil, false, valuetypes.CXSuccess
	}

	/*
		options.printEnv checks for flags string "env"
		if exits print cx env
		$cx --env
	*/
	if options.printEnv {
		printEnv(programRunStdoutWriterOf(host))
		return options, nil, nil, nil, false, valuetypes.CXSuccess
	}

	/*
		checkenv checks  for command line argument string "env"
		if exits print env
		$cx env
	*/
	if checkenv(args) {
		printEnv(programRunStdoutWriterOf(host))
		return options, nil, nil, nil, false, valuetypes.CXSuccess
	}

	/*
		options.debugFileAccess prints open/close file events"
		$cx --debug-file-access
		$cx -Df
	*/
	if options.debugFileAccess {
		filelog.HostFileAccessLogEnabledSetFon(true)
	}

	// parseFlags has refused malformed sizes. The cap comes first, as it
	// limits the initial heap.
	if options.maxHeap != "" {
		opcodetable.HeapSizeMaxBytes = memorySizeLimit(stderr, "heap-max", options.maxHeap, opcodetable.EscapeOffsetFlag/2)
	}
	if options.initialHeap != "" {
		opcodetable.HeapSizeInit = memorySizeLimit(stderr, "heap-initial", options.initialHeap, opcodetable.HeapSizeMaxBytes)
	}
	if options.stackSizeText != "" {
		opcodetable.StackSizeBytes = memorySizeLimit(stderr, "stack-size", options.stackSizeText, opcodetable.EscapeOffsetFlag/4)
	}
	// Memory stays below constants.EscapeOffsetFlag.
	programrun.ExecutorMemoryLimitsClamp()

	/*
		options.minHeapFreeRatio checks for flags string "--min-heap-free"
		$cx --min-heap-free
	*/
	if options.minHeapFreeRatio != float64(0) {
		opcodetable.MinHeapFreeRatio = float32(options.minHeapFreeRatio)
	}

	/*
		options.maxHeapFreeRatio checks for flags string "--max-heap-free"
		$cx --max-heap-free
	*/
	if options.maxHeapFreeRatio != float64(0) {
		opcodetable.MaxHeapFreeRatio = float32(options.maxHeapFreeRatio)
	}

	// options, file pointers, filenames
	cxArgs, sourceFiles, sourceCode, err := compilehost.ProjectDirectoryParse(commandLine.Args(), true)
	if err != nil {
		fmt.Fprintln(stderr, err.Error())
		return options, nil, nil, nil, false, valuetypes.CXCompilationError
	}

	// Propagate some options out to other packages.
	profiling.DebugProfileRate = options.debugProfile

	profiling.DebugProfile = profiling.DebugProfileRate > 0

	// Init 4-9 run here, after the flags, so the heap flags size the program.
	// Init 1-3 are package vars (see the VIOLATION comments).
	// Init 4-6: the constants of cx, os, net, gl, glfw and al.
	constants := embedding.LibrariesConstantTableMakeFof()
	// Init 7: the program state
	// OBJMODEL: state.CXProgramMng.CXProgramCreate(), phase 4 #371.
	// Also state.CXProgramMng.CXProgramRemove(gid), phase 4 #371. Site S0062 S0063.
	prgrm := registry.CxAstWithoutPackagesMakeFof()
	*compileState = *astbuild.CxCompileStateMakeFof(prgrm, constants)
	// Init 8: native packages in the program and the global opcode tables
	registry.PackagesRegister(prgrm)
	programRunHostApply(prgrm, host)
	prgrm.ProgramSourcePath = sourceDirectory
	prgrm.ProgramDebugGoStack = options.debugGoStack
	prgrm.ProgramFileLogEnable(options.debugFileAccess)
	compilehost.CompileHostProvide(prgrm)
	compileropcodes.LibraryCompilerSet(prgrm, embedding.CxSourceCompilerInGo{CxSourceCompilerInGoRunning: prgrm, CxSourceCompilerInGoConstants: constants})
	prgrm.CxIrState.CxIrStateCompileTarget.CompileTargetExecutor = ast.CompileTargetExecutorName(options.executor)
	// Init 9: built-in opcode and operator tables

	enableList, disableList := extensionLibrariesLeaveOut(options.enable), extensionLibrariesLeaveOut(options.disable)
	extension.RegisteredLibrariesEnabledSetFon(options.enable, options.disable)
	enabled, operations, problem := librariesEnabledParse(enableList)
	if problem == "" {
		problem = librariesDisabledApply(disableList, &enabled, &operations)
	}
	if problem != "" {
		fmt.Fprintln(stderr, problem)
		return options, nil, sourceCode, nil, false, valuetypes.CXCompilationError
	}
	prgrm.ProgramExtensionLibrariesCopy()
	prgrm.ProgramLibrariesEnabled = enabled
	prgrm.ProgramOperationsEnabled = operations
	mode, found := output.CxIrRunOutputModeByNameFindFof(output.CxIrRunOutputModeName(options.outputMode))
	if !found {
		fmt.Fprintf(stderr, "unknown --output-mode %q, want batch, instant or thread\n", options.outputMode)
		return options, nil, sourceCode, nil, false, valuetypes.CXCompilationError
	}
	prgrm.ProgramOutputMode = mode
	netSource, problem := netSourceOf(options)
	if problem != "" {
		fmt.Fprintln(stderr, problem)
		return options, nil, sourceCode, nil, false, valuetypes.CXCompilationError
	}

	prgrm.ProgramRun.CxIrRunState.CxRunStateNetSource = netSource

	return options, cxArgs, sourceCode, sourceFiles, true, valuetypes.CXSuccess
}
