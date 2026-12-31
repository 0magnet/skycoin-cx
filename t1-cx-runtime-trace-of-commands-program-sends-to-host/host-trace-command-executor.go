// Package hosttrace traces the host commands and the osproc runs of a run
// for a viewer. A HostTraceCommandExecutor wraps the provider of the run, the recorder
// seam of docs/Sandbox.md, and hands each command, its result and its time
// to a HostTraceSink. The host installs it only when tracing is on, so a run
// without a trace runs no code of this package (docs/Requirements.md 14).
package hosttrace

import (
	"time"

	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-runtime-commands-program-sends-to-host"
)

// HostTraceCommandExecutor runs every command on the provider it wraps and hands it
// to its sink. It reads the content of a file the run creates before the
// open and after the close, two more commands on the wrapped provider, so
// it wraps a provider that runs commands, never a replay provider.
type HostTraceCommandExecutor struct {
	hostTraceCommandExecutorInner       hostcommand.HostCommandExecutor
	hostTraceCommandExecutorSink        HostTraceSink
	hostTraceCommandExecutorFiles       map[int64]*traceFile
	hostTraceCommandExecutorHostCommand HostTraceHostCommand
}

// HostTraceCommandExecutorMakeFof returns a provider that runs commands on inner and
// traces them to sink.
func HostTraceCommandExecutorMakeFof(inner hostcommand.HostCommandExecutor, sink HostTraceSink) *HostTraceCommandExecutor {
	return &HostTraceCommandExecutor{hostTraceCommandExecutorInner: inner, hostTraceCommandExecutorSink: sink, hostTraceCommandExecutorFiles: map[int64]*traceFile{}}
}

// HostCommandExecutorCommandClassReadFof is the class of the wrapped provider.
func (provider *HostTraceCommandExecutor) HostCommandExecutorCommandClassReadFof(kind hostcommand.HostCommandTypeCode) hostcommand.HostCommandClass {
	return provider.hostTraceCommandExecutorInner.HostCommandExecutorCommandClassReadFof(kind)
}

// HostCommandExecutorCommandExecuteFon runs command on the wrapped provider and traces it.
// VIOLATION HOST-040: T, reads the clock of the host to time a command. It moves to a host package.
func (provider *HostTraceCommandExecutor) HostCommandExecutorCommandExecuteFon(command *hostcommand.HostCommand, commandResult *hostcommand.HostCommandResult) {
	creating := command.HostCommandTypeCode == hostcommand.HostCommandTypeCodeFileOpen && command.HostCommandIntegers[0] != hostcommand.HostCommandFileOpenModeRead
	var before []byte
	beforeFound := false
	if creating {
		before, beforeFound = provider.contentRead(command.HostCommandBytes)
	}
	start := time.Now()
	provider.hostTraceCommandExecutorInner.HostCommandExecutorCommandExecuteFon(command, commandResult)
	elapsedNanoseconds := time.Since(start).Nanoseconds()

	entry := &provider.hostTraceCommandExecutorHostCommand
	*entry = HostTraceHostCommand{HostTraceHostCommandStartNano: start.UnixNano(), HostTraceHostCommandDurationNano: elapsedNanoseconds, HostTraceHostCommandInput: command, HostTraceHostCommandResult: commandResult}
	switch command.HostCommandTypeCode {
	case hostcommand.HostCommandTypeCodeFileOpen:
		entry.HostTraceHostCommandPath = command.HostCommandBytes
		if commandResult.HostCommandResultCode == 0 {
			provider.hostTraceCommandExecutorFiles[commandResult.HostCommandResultResource] = &traceFile{
				traceFilePath:        append([]byte(nil), command.HostCommandBytes...),
				traceFileMode:        command.HostCommandIntegers[0],
				traceFileWritten:     command.HostCommandIntegers[0] == hostcommand.HostCommandFileOpenModeCreate,
				traceFileBeforeFound: beforeFound,
				traceFileBefore:      before,
			}
		}
	case hostcommand.HostCommandTypeCodeFileRead, hostcommand.HostCommandTypeCodeFileReadAtOffset, hostcommand.HostCommandTypeCodeFileWrite, hostcommand.HostCommandTypeCodeFileWriteAtOffset, hostcommand.HostCommandTypeCodeFileSeek, hostcommand.HostCommandTypeCodeFileSync:
		if len(command.HostCommandBytes) > 0 && command.HostCommandTypeCode == hostcommand.HostCommandTypeCodeFileRead {
			entry.HostTraceHostCommandPath = command.HostCommandBytes
			break
		}
		if file := provider.hostTraceCommandExecutorFiles[command.HostCommandResource]; file != nil {
			entry.HostTraceHostCommandPath = file.traceFilePath
			if command.HostCommandTypeCode == hostcommand.HostCommandTypeCodeFileWrite || command.HostCommandTypeCode == hostcommand.HostCommandTypeCodeFileWriteAtOffset {
				file.traceFileWritten = true
			}
		}
	case hostcommand.HostCommandTypeCodeFileClose:
		file := provider.hostTraceCommandExecutorFiles[command.HostCommandResource]
		if file == nil {
			break
		}
		delete(provider.hostTraceCommandExecutorFiles, command.HostCommandResource)
		entry.HostTraceHostCommandPath = file.traceFilePath
		if file.traceFileWritten {
			// The read after the close may reuse the buffers of result, which
			// a close leaves empty.
			after, _ := provider.contentRead(file.traceFilePath)
			entry.HostTraceHostCommandWritten = true
			entry.HostTraceHostCommandContentBeforeFound = file.traceFileBeforeFound
			entry.HostTraceHostCommandContentBefore = file.traceFileBefore
			entry.HostTraceHostCommandContentAfter = after
		}
	case hostcommand.HostCommandTypeCodeFileRemove, hostcommand.HostCommandTypeCodeDirectoryTreeCreate, hostcommand.HostCommandTypeCodeDirectoryTreeRemove, hostcommand.HostCommandTypeCodeDirectoryEntriesRead:
		entry.HostTraceHostCommandPath = command.HostCommandBytes
	}
	provider.hostTraceCommandExecutorSink.HostTraceHostCommandWriteFon(entry)
}

// contentRead reads the whole file at path on the wrapped provider and
// returns a copy, and false when it cannot be read.
func (provider *HostTraceCommandExecutor) contentRead(path []byte) ([]byte, bool) {
	command := hostcommand.HostCommandFileReadWholeMakeFof(path)
	var commandResult hostcommand.HostCommandResult
	provider.hostTraceCommandExecutorInner.HostCommandExecutorCommandExecuteFon(&command, &commandResult)
	if commandResult.HostCommandResultCode != 0 {
		return nil, false
	}
	return append([]byte{}, commandResult.HostCommandResultBytes...), true
}
