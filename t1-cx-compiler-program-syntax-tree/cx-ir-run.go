package ast

import (
	"bufio"
	"io"
	"sync/atomic"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-runtime-commands-program-sends-to-host"
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"
	output "github.com/skycoin/skycoin-cx/t0-cx-runtime-program-output-writer"
	terminal "github.com/skycoin/skycoin-cx/t0-cx-runtime-program-terminal"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	stringpool "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-names-stored-once"
	fileprovider "github.com/skycoin/skycoin-cx/t1-cx-runtime-file-command-executor"
	runstate "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-state-outside-memory"
	hosttrace "github.com/skycoin/skycoin-cx/t1-cx-runtime-trace-of-commands-program-sends-to-host"
)

// CxIrRun is one run of a program, its call stack, its host and what the
// run left. Its memory stays in CXProgram until step 4 of the split,
// see docs/ObjectModel.md.
type CxIrRun struct {
	// OBJMODEL: []CXCallGid or CXCallGid, phase 5 #367.
	// Now objects held by value, site S0186.
	// VIOLATION VMSIZE-029: a slice, sized once before the run, #418.
	CxIrRunCallStack    []CXCall                   // Collection of function calls. Call stack is not in CX Memory.
	CxIrRunCallStackTop valuetypes.CxMemoryAddress // What function call is the currently being executed in the CxIrRunCallStack
	CxIrRunHalted       bool                       // Utility field for the runtime. Indicates if a CX program has already finished or not.

	// CxIrRunRuntimeError is the runtime error that ended the old loop, printed by
	// the printer package once the loop has returned.
	CxIrRunRuntimeError RuntimeErrorRecord

	// CxIrRunFileSystem is the backing every file opcode reaches its files
	// through, set by the host before the run, see sandbox.FileSystem and
	// #433. Nil means file opcodes fail.
	// VIOLATION HOST-070: H, the program holds the files of the host. It moves to a host package.
	CxIrRunFileSystem sandbox.FileSystem

	// CxIrRunHostCommandExecutor runs the host commands of the run, set by the host
	// before the run, such as a recorder, see docs/Sandbox.md. Nil runs the
	// file commands on CxIrRunFileSystem, see ProgramHostProviderOf.
	// VIOLATION HOST-071: H, the program holds the old command layer beside the ABI. It moves to a host package.
	CxIrRunHostCommandExecutor hostcommand.HostCommandExecutor
	// CxIrRunOsprocRun runs osproc.CommandExecuteWithJoinedOutput for vm, set by the osproc library when it
	// links, see fileopcodes.OsCommandExecuteFon. Nil in a build without it.
	// VIOLATION HOST-072: H, the program holds a function that starts a process. It moves to a host package.
	CxIrRunOsprocRun OsprocProgramCommandRunFunction
	// CxIrRunOsprocCommandRun answers the osproc.CommandExecuteWithJoinedOutput calls of both loops in
	// place of a started process, set by a host that embeds the run. Nil
	// starts a process. The trace of the run records what it returns.
	CxIrRunOsprocCommandRun OsprocCommandRunFunction

	// CxIrRunStdoutWriter and CxIrRunStderrWriter take the output of the run,
	// set by a host that embeds it. Nil writes to the os.Stdout and os.Stderr
	// of the moment, see ProgramStdoutWriterOf and ProgramStderrWriterOf.
	// VIOLATION HOST-073: H, the program holds the output streams of the host. It moves to a host package.
	CxIrRunStdoutWriter io.Writer
	CxIrRunStderrWriter io.Writer

	// os.ProgramExitWithCode on the old loop sets CxIrRunExitCalled and CxIrRunExitCode and
	// halts the program. It never ends the process.
	CxIrRunExitCalled bool
	CxIrRunExitCode   int32

	// CxIrRunStopRequested asks the run to stop, set from any goroutine by
	// ProgramStopRequest. The old loop reads it at every step and vm at every
	// backward jump. CxIrRunStopped records that the old loop stopped for it.
	// VIOLATION HOST-075: H, another goroutine stops the run at a step that differs by run, needs that step in the record.
	CxIrRunStopRequested atomic.Bool
	CxIrRunStopped       bool
	// CxIrRunInterruptRequested makes the run call ProgramInterruptServe where it looks for a
	// stop. A stop sets it, and so does a host that lets its programs run in turns.
	CxIrRunInterruptRequested atomic.Bool
	// CxIrRunTurnNextWait ends the turn of the run, clears CxIrRunInterruptRequested and waits for
	// the next turn. It returns false when the host stopped the run. Nil for a run without turns.
	CxIrRunTurnNextWait func() bool

	// CxIrRunTimeWaitReturns makes RunCompiled return at a wait for a time, with
	// CxIrRunTimeWaiting true, when its caller waits itself. The next RunCompiled
	// goes on. False waits in place.
	CxIrRunTimeWaitReturns bool
	CxIrRunTimeWaiting     bool

	// CxIrRunAssertFailed records a failed assert or test of the old loop.
	CxIrRunAssertFailed bool

	// CxIrRunVmOutputWriters are the writers a vm run of this program prints
	// through, one per output mode, made at the first run in the mode.
	CxIrRunVmOutputWriters [output.CxIrRunOutputModeCount]*output.CxIrRunOutputWriter

	// CxIrRunOsprocTraceSink receives each osproc.CommandExecuteWithJoinedOutput and
	// osproc.CommandExecuteWithSeparateOutputs when the host traces the run, nil otherwise.
	// CxIrRunOsprocCallPool and CxIrRunOsprocCommandWords hold the words of
	// the command of one osproc call and are reset when the call starts.
	// VIOLATION HOST-076: H, the program holds the trace of the host. It moves to a host package.
	CxIrRunOsprocTraceSink    hosttrace.HostTraceSink
	CxIrRunOsprocCallPool     stringpool.StringPool
	CxIrRunOsprocCommandWords []stringpool.StringGid
	// cxIrRunFileProvider is the provider ProgramHostProviderOf gives when
	// CxIrRunHostCommandExecutor is nil.
	// VIOLATION HOST-077: H, the program holds the old command layer beside the ABI. It moves to a host package.
	cxIrRunFileProvider fileprovider.HostCommandFileExecutor
	// CxIrRunFiles is the file library of the run, its open files and its file
	// log, and CxIrRunOsLibrary what its opcodes keep on the old loop.
	CxIrRunFiles     ProgramFileState
	CxIrRunOsLibrary OsLibraryState

	// CxIrRunInputValues and CxIrRunOutputValues hold the operands of the
	// native opcode the old loop runs, sized by RunBuffersPrepare (#407).
	CxIrRunInputValues  []CXValue
	CxIrRunOutputValues []CXValue

	// CxIrRunFormatBuffer is the scratch the print, printf and str conversion
	// opcodes format into, kept between them so they do not allocate (#412).
	CxIrRunFormatBuffer []byte

	// CxIrRunCallbackValues hold the operands of the nested loops Callback
	// runs, one set per depth of nesting, and CxIrRunCallbackDepth counts the
	// loops running. RunBuffersPrepare sizes the first set (#407).
	CxIrRunCallbackValues []CXCallbackValues
	CxIrRunCallbackDepth  int

	// CxIrRunStdin is the one reader read() takes lines from for the whole run,
	// set by ProgramStdinInit, see skycoin/cx#110. Nil reads as end of input.
	// VIOLATION HOST-078: H, the program holds the stdin of the host.
	// It needs the command cx-host-abi.standard-input_read-bytes-to-byte-buffer.
	CxIrRunStdin *bufio.Reader

	// CxIrRunTerminal is the terminal library of the program, its arguments,
	// input and screen.
	// VIOLATION HOST-079: H, the program holds the terminal of the host. It needs the new command
	// cx-host-abi.terminal_bytes-write.
	CxIrRunTerminal terminal.CxIrRunTerminalState

	// CxIrRunState owns the managers of the run, see docs/RunState.md.
	CxIrRunState runstate.CxRunState

	// CxIrRunNet is the net library of the run, its sockets, batch and clock,
	// set by the executor when the program uses the library, nil otherwise.
	// VIOLATION HOST-080: H, the program holds the sockets of the host. It moves to a host package.
	CxIrRunNet *ProgramNetState

	// CxIrRunHostReference names the ring of the run and its host, set by
	// the executor when the program uses the library, nil otherwise.
	CxIrRunHostReference *cxabi.CxAbiCxIrRunHostReference
	// CxIrRunCxAbiHost answers the commands of the host ABI, set by the host
	// before the run, such as a recorder. Nil is a live host.
	CxIrRunCxAbiHost cxabi.CxAbiHost

	// CxIrRunRandomSeeded lets the program use the rand opcodes without
	// --enable=random. A host sets it with a CxIrRunCxAbiHost whose random bits
	// are the same on every run, see cxabihostoperatingsystem.CxAbiHostOperatingSystemMakeFof.
	CxIrRunRandomSeeded bool

	// cxIrRunMemoryReleased is true once ProgramMemoryRelease took the memory.
	cxIrRunMemoryReleased bool

	// CxIrRunStepLimit is the most steps a run may take, 0 for no limit, and
	// CxIrRunStepCount the steps taken. A step is one expression of the old
	// loop that is not a line marker.
	CxIrRunStepLimit uint64
	CxIrRunStepCount uint64
}
