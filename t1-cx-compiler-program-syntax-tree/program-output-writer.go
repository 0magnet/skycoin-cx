package ast

import (
	"io"
	"os"
)

// OsprocCommandRunFunction runs one osproc.CommandExecuteWithJoinedOutput: command in directory, its
// output cut to outputSizeMaxBytes bytes when outputSizeMaxBytes is above 0,
// given up after timeoutMilliseconds when timeoutMilliseconds is above 0.
type OsprocCommandRunFunction func(command []byte, outputSizeMaxBytes int32, timeoutMilliseconds int32, directory []byte) (runError int32, exitCode int32, output []byte)

// ProgramStdoutWriterOf returns the writer the standard output of prgrm goes
// to: CxIrRunStdoutWriter when the host set one, otherwise os.Stdout.
// VIOLATION HOST-086: S, falls back to the stdout of the host.
// It needs the new command cx-host-abi.standard-output_bytes-write.
func (prgrm *CXProgram) ProgramStdoutWriterOf() io.Writer {
	if prgrm.ProgramRun.CxIrRunStdoutWriter != nil {
		return prgrm.ProgramRun.CxIrRunStdoutWriter
	}
	return os.Stdout
}

// ProgramStderrWriterOf returns the writer the standard error of prgrm goes
// to: CxIrRunStderrWriter when the host set one, otherwise os.Stderr.
// VIOLATION HOST-087: S, falls back to the stderr of the host.
// It needs the new command cx-host-abi.standard-error_bytes-write.
func (prgrm *CXProgram) ProgramStderrWriterOf() io.Writer {
	if prgrm.ProgramRun.CxIrRunStderrWriter != nil {
		return prgrm.ProgramRun.CxIrRunStderrWriter
	}
	return os.Stderr
}

// ProgramExitHalt ends the run of prgrm with exitCode for os.ProgramExitWithCode. The process
// goes on, and cx itself exits with the code of its run.
func (prgrm *CXProgram) ProgramExitHalt(exitCode int32) {
	prgrm.ProgramRun.CxIrRunExitCalled = true
	prgrm.ProgramRun.CxIrRunExitCode = exitCode
	prgrm.ProgramRun.CxIrRunHalted = true
}

// ProgramStopRequest asks the run of prgrm to stop. It may be called from
// any goroutine once the run plan of prgrm is built. It ends the wait of a
// net.SocketsSendQueuedBytesAndCollectEvents or of the clock. The old loop stops before its next step and vm at its next
// backward jump, and the run ends with valuetypes.CXRuntimeStopped.
func (prgrm *CXProgram) ProgramStopRequest() {
	prgrm.ProgramRun.CxIrRunStopRequested.Store(true)
	prgrm.ProgramRun.CxIrRunInterruptRequested.Store(true)
	programNetStop(prgrm)
	if prgrm.ProgramRun.CxIrRunHostReference != nil {
		prgrm.ProgramRun.CxIrRunHostReference.CxAbiCxIrRunHostReferenceClockWaitEndFon()
	}
}

// ProgramInterruptServe waits for the next turn of the run after CxIrRunInterruptRequested. It
// returns false when the host stopped the run, and then leaves the request in place.
func (prgrm *CXProgram) ProgramInterruptServe() bool {
	if !prgrm.ProgramRun.CxIrRunStopRequested.Load() && prgrm.ProgramRun.CxIrRunTurnNextWait != nil && !prgrm.ProgramRun.CxIrRunTurnNextWait() {
		// The goroutine of the host that requests the stop may still wait for a processor.
		prgrm.ProgramRun.CxIrRunStopRequested.Store(true)
	}
	if prgrm.ProgramRun.CxIrRunStopRequested.Load() {
		prgrm.ProgramRun.CxIrRunInterruptRequested.Store(true)
		return false
	}
	return true
}

// ProgramStopCheck reports whether the host asked prgrm to stop. When it
// did, it halts the old loop and sets CxIrRunStopped.
func (prgrm *CXProgram) ProgramStopCheck() bool {
	if !prgrm.ProgramRun.CxIrRunInterruptRequested.Load() || prgrm.ProgramInterruptServe() {
		return false
	}
	prgrm.ProgramRun.CxIrRunStopped = true
	prgrm.ProgramRun.CxIrRunHalted = true
	return true
}
