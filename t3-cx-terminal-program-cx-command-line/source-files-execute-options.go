package cx

import (
	"context"
	"io"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"
	terminal "github.com/skycoin/skycoin-cx/t0-cx-runtime-program-terminal"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	cxabihostserver "github.com/skycoin/skycoin-cx/t2-cx-operating-system-access-abi-server-for-several-agents"
)

// SourceFilesExecuteOptions are what the host gives a run of SourceFilesExecuteFon. A nil field
// takes what the cx command takes.
type SourceFilesExecuteOptions struct {
	// SourceFilesExecuteOptionsStdoutWriter and SourceFilesExecuteOptionsStderrWriter take
	// the output of the run, os.Stdout and os.Stderr when nil.
	SourceFilesExecuteOptionsStdoutWriter io.Writer
	SourceFilesExecuteOptionsStderrWriter io.Writer
	// SourceFilesExecuteOptionsStdinReader is the input of read() and of the terminal
	// library. Nil reads as the end of input.
	SourceFilesExecuteOptionsStdinReader io.Reader
	// SourceFilesExecuteOptionsScreen is the screen of the terminal library. Nil
	// writes to standard output and has no keys, no size and no raw mode.
	SourceFilesExecuteOptionsScreen terminal.CharacterScreen
	// SourceFilesExecuteOptionsOsprocCommandRun answers osproc.CommandExecuteWithJoinedOutput in place of a
	// started process. Nil starts a process, as cx does.
	SourceFilesExecuteOptionsOsprocCommandRun ast.OsprocCommandRunFunction
	// SourceFilesExecuteOptionsStopContext stops the run when it is done, even a run
	// that makes no host calls. The old loop stops before its next step and
	// vm at its next backward jump. The run prints no error and SourceFilesExecuteFon
	// returns valuetypes.CXRuntimeStopped. Nil never stops the run.
	SourceFilesExecuteOptionsStopContext context.Context
	// SourceFilesExecuteOptionsFileSystem is the backing of the file library in
	// place of the one --file-system and --sandbox open. The host keeps it
	// and closes it after the run. A backing given to several programs is
	// called from their goroutines at once. Nil opens the backing as cx does.
	SourceFilesExecuteOptionsFileSystem sandbox.FileSystem

	// SourceFilesExecuteOptionsStateReader reads what the run does while it runs. The
	// host makes one for each run. Nil reads nothing.
	SourceFilesExecuteOptionsStateReader *SourceFilesExecuteStateReader

	// SourceFilesExecuteOptionsSourceText is the CX source of the run in place of source files in the
	// arguments. It is named main.cx and imports no package from a file. Empty uses the files.
	SourceFilesExecuteOptionsSourceText string

	// SourceFilesExecuteOptionsDecodeExecutor runs the decodes of sys/cx_host_abi_llm_asynchronous.
	// The host makes one for each run and stops it after the run. Nil refuses each decode.
	SourceFilesExecuteOptionsDecodeExecutor cxabi.CxAbiLlmDecodeExecutor

	// SourceFilesExecuteOptionsCxAbiHost answers the commands of the host ABI, with the
	// clock and random functions, for one run. It does not answer sys/os or the other
	// libraries. Nil uses the computer.
	SourceFilesExecuteOptionsCxAbiHost cxabi.CxAbiHost

	// SourceFilesExecuteOptionsCxIrRunTurnQueue lets the programs of a host run in turns. Nil
	// runs the program at once. A compile takes no turn.
	SourceFilesExecuteOptionsCxIrRunTurnQueue *cxabihostserver.CxIrRunTurnQueue

	// programRunStateRelease ends the part of the run that holds
	// programRunStateLock. SourceFilesExecuteFon sets it.
	programRunStateRelease func()
}
