package cxabihostserver

import (
	"context"
	"encoding/binary"
	"slices"
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"
)

// cxAbiHostServerStateCommandExecute executes one command in place and sends its output. The
// output of cx-ir-run_wait-for-exit-code goes out at the end of the run.
func (server *CxAbiHostServerState) cxAbiHostServerStateCommandExecute(event cxAbiHostConnectionCommand) {
	connection := server.cxAbiHostServerStateConnections.CxAbiHostConnectionFind(event.cxAbiHostConnectionCommandConnectionGid)
	if connection == nil {
		return
	}
	command := event.cxAbiHostConnectionCommandStructBytes
	definition, found := cxAbiHostServerCommandStructDefinitionFindFof(command.CxAbiCommandStructTypeCodeReadFof())
	commandError := cxabi.CxAbiCommandStructErrorCodeNone
	switch {
	case !found:
		commandError = cxabi.CxAbiCommandStructErrorCodeCommandUnsupported
	case len(command) < cxAbiHostServerCommandStructFixedSizeBytesReadFof(definition):
		commandError = cxabi.CxAbiCommandStructErrorCodeInputOutOfRange
	case definition.CxAbiCommandStructDefinitionTypeCode == CxAbiHostServerCommandStructTypeCodeAgentIdentifyByAgentKey:
		if server.cxAbiHostServerStateAgentIndexFind(command) != connection.CxAbiHostConnectionAgentIndex {
			commandError = cxabi.CxAbiCommandStructErrorCodeAgentKeyInvalid
		}
	case definition.CxAbiCommandStructDefinitionTypeCode == CxAbiHostServerCommandStructTypeCodeHostStateCreate:
		commandError = server.hostStateCreate(connection, command)
	default:
		gid := cxabi.CxAbiHostStateGid(command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructHeaderSizeBytes))
		if !connection.CxAbiHostConnectionHostStateAllowedFof(gid) {
			commandError = cxabi.CxAbiCommandStructErrorCodeHostStateGidInvalid
			break
		}
		run := &server.cxAbiHostServerStateCxIrRuns[cxabi.CxAbiHostStateGidReadIndex(gid)]
		switch definition.CxAbiCommandStructDefinitionTypeCode {
		case CxAbiHostServerCommandStructTypeCodeHostStateRemove:
			server.cxAbiHostServerStateHostStateRemove(connection, gid)
		case CxAbiHostServerCommandStructTypeCodeCxIrRunStartFromCxSource:
			commandError = server.cxIrRunStart(run, gid, command)
		case CxAbiHostServerCommandStructTypeCodeCxIrRunWaitForExitCode:
			if run.cxAbiHostServerCxIrRunRunningCheckFof() && run.cxAbiHostServerCxIrRunExitCodeRead == nil {
				run.cxAbiHostServerCxIrRunExitCodeRead, run.cxAbiHostServerCxIrRunExitCodeReadConnection = command, event.cxAbiHostConnectionCommandConnectionGid
				return
			}
			commandError = cxIrRunExitCodeRead(run, command)
		case CxAbiHostServerCommandStructTypeCodeCxIrRunReadPrintedBytes:
			command, commandError = server.cxIrRunPrintedBytesRead(run, command)
		case CxAbiHostServerCommandStructTypeCodeCxIrRunStop:
			commandError = cxabi.CxAbiCommandStructErrorCodeCxIrRunNotStarted
			if run.cxAbiHostServerCxIrRunStop != nil {
				run.cxAbiHostServerCxIrRunStop()
				commandError = cxabi.CxAbiCommandStructErrorCodeNone
			}
		}
	}
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
	connection.cxAbiHostConnectionOutputs <- command
}

// hostStateCreate makes an environment that only this connection may use.
func (server *CxAbiHostServerState) hostStateCreate(connection *CxAbiHostConnection, command cxabi.CxAbiCommandStructBytes) cxabi.CxAbiCommandStructErrorCode {
	fileSystem := sandbox.FileSystemMemoryMake()
	options := CxAbiHostFilesInMemoryOptions{
		CxAbiHostFilesInMemoryOptionsFileSystem:                fileSystem,
		CxAbiHostFilesInMemoryOptionsClockWallStartNanoseconds: command.CxAbiCommandStructFieldReadFof(CxAbiHostServerHostStateCreateInputClockWallStartNanosecondsSince1970UtcOffset),
	}
	copy(options.CxAbiHostFilesInMemoryOptionsRandomSeed[:], command[CxAbiHostServerHostStateCreateInputRandomNumberGeneratorSeedOffset:CxAbiHostServerHostStateCreateInputRandomNumberGeneratorSeedOffset+cxabi.CxAbiCommandStructFieldSizeBytes])
	host, created := CxAbiHostFilesInMemoryCreateFon(server.cxAbiHostServerStateHostStates, options)
	if !created {
		return cxabi.CxAbiCommandStructErrorCodeHostStateMngFull
	}
	gid := host.CxAbiHostFilesInMemoryStateGid
	connection.CxAbiHostConnectionHostStateGids = append(connection.CxAbiHostConnectionHostStateGids, gid)
	server.cxAbiHostServerStateCxIrRuns[cxabi.CxAbiHostStateGidReadIndex(gid)] = cxAbiHostServerCxIrRun{cxAbiHostServerCxIrRunHost: host, cxAbiHostServerCxIrRunFileSystem: fileSystem}
	command.CxAbiCommandStructFieldWriteFon(CxAbiHostServerHostStateCreateOutputHostStateGidOffset, int64(gid))
	return cxabi.CxAbiCommandStructErrorCodeNone
}

// cxAbiHostServerStateHostStateRemove takes the environment from the connection and stops
// its run. The slot is free when the run has ended.
func (server *CxAbiHostServerState) cxAbiHostServerStateHostStateRemove(connection *CxAbiHostConnection, gid cxabi.CxAbiHostStateGid) {
	connection.CxAbiHostConnectionHostStateGids = slices.DeleteFunc(connection.CxAbiHostConnectionHostStateGids, func(allowed cxabi.CxAbiHostStateGid) bool { return allowed == gid })
	run := &server.cxAbiHostServerStateCxIrRuns[cxabi.CxAbiHostStateGidReadIndex(gid)]
	if run.cxAbiHostServerCxIrRunRunningCheckFof() {
		run.cxAbiHostServerCxIrRunHostStateRemoved = true
		run.cxAbiHostServerCxIrRunStop()
		return
	}
	server.cxAbiHostServerStateHostStateRelease(gid)
}

func (server *CxAbiHostServerState) cxAbiHostServerStateHostStateRelease(gid cxabi.CxAbiHostStateGid) {
	server.cxAbiHostServerStateCxIrRuns[cxabi.CxAbiHostStateGidReadIndex(gid)] = cxAbiHostServerCxIrRun{}
	server.cxAbiHostServerStateHostStates.CxAbiHostStateRemove(gid)
}

// cxIrRunStart starts a run of the CX source in command on its own goroutine.
func (server *CxAbiHostServerState) cxIrRunStart(run *cxAbiHostServerCxIrRun, gid cxabi.CxAbiHostStateGid, command cxabi.CxAbiCommandStructBytes) cxabi.CxAbiCommandStructErrorCode {
	byteCount := command.CxAbiCommandStructFieldReadFof(CxAbiHostServerCxIrRunStartFromCxSourceInputCxSourceByteCountOffset)
	if byteCount < 0 || byteCount > int64(len(command)-CxAbiHostServerCxIrRunStartFromCxSourceInputCxSourceBytesOffset) {
		return cxabi.CxAbiCommandStructErrorCodeInputOutOfRange
	}
	if run.cxAbiHostServerCxIrRunRunningCheckFof() {
		return cxabi.CxAbiCommandStructErrorCodeCxIrRunNotEnded
	}
	if state := server.cxAbiHostServerStateHostStates.CxAbiHostStateFind(gid); state != nil {
		state.CxAbiHostStateCxIrRunRemoveFon()
	}
	stop, runStop := context.WithCancel(context.Background())
	printed := &cxAbiHostServerPrintedBytes{cxAbiHostServerPrintedBytesByteCountMaximum: server.cxAbiHostServerStateOptions.CxAbiHostServerOptionsPrintedByteCountMaximum, cxAbiHostServerPrintedBytesRunStop: runStop}
	run.cxAbiHostServerCxIrRunPrinted, run.cxAbiHostServerCxIrRunStop = printed, runStop
	run.cxAbiHostServerCxIrRunEnded, run.cxAbiHostServerCxIrRunExitCode = false, 0
	input := CxAbiHostServerCxIrRunInput{
		CxAbiHostServerCxIrRunInputHost:          run.cxAbiHostServerCxIrRunHost,
		CxAbiHostServerCxIrRunInputFileSystem:    run.cxAbiHostServerCxIrRunFileSystem,
		CxAbiHostServerCxIrRunInputCxSource:      slices.Clone(command[CxAbiHostServerCxIrRunStartFromCxSourceInputCxSourceBytesOffset:][:byteCount]),
		CxAbiHostServerCxIrRunInputPrintedWriter: printed,
		CxAbiHostServerCxIrRunInputStop:          stop,
		CxAbiHostServerCxIrRunInputTurnQueue:     server.cxAbiHostServerStateTurnQueue,
	}
	server.cxAbiHostServerStateRunningCount++
	server.cxAbiHostServerStateMemoryReturn.Stop()
	execute, ends := server.cxAbiHostServerStateOptions.CxAbiHostServerOptionsCxIrRunExecute, server.cxAbiHostServerStateCxIrRunEnds
	go func() {
		defer runStop()
		ends <- cxAbiHostServerCxIrRunEnd{gid, execute(input)}
	}()
	return cxabi.CxAbiCommandStructErrorCodeNone
}

// cxAbiHostServerStateCxIrRunEnd keeps the exit code of an ended run and sends it to the
// agent that waits for it.
func (server *CxAbiHostServerState) cxAbiHostServerStateCxIrRunEnd(end cxAbiHostServerCxIrRunEnd) {
	server.cxAbiHostServerStateRunningCount--
	if server.cxAbiHostServerStateRunningCount == 0 {
		server.cxAbiHostServerStateMemoryReturn.Reset(CxAbiHostServerMemoryReturnDelayMilliseconds * time.Millisecond)
	}
	run := &server.cxAbiHostServerStateCxIrRuns[cxabi.CxAbiHostStateGidReadIndex(end.cxAbiHostServerCxIrRunEndHostStateGid)]
	run.cxAbiHostServerCxIrRunEnded, run.cxAbiHostServerCxIrRunExitCode = true, end.cxAbiHostServerCxIrRunEndExitCode
	if command := run.cxAbiHostServerCxIrRunExitCodeRead; command != nil {
		run.cxAbiHostServerCxIrRunExitCodeRead = nil
		command.CxAbiCommandStructErrorCodeWriteFon(cxIrRunExitCodeRead(run, command))
		if connection := server.cxAbiHostServerStateConnections.CxAbiHostConnectionFind(run.cxAbiHostServerCxIrRunExitCodeReadConnection); connection != nil {
			connection.cxAbiHostConnectionOutputs <- command
		}
	}
	if run.cxAbiHostServerCxIrRunHostStateRemoved {
		server.cxAbiHostServerStateHostStateRelease(end.cxAbiHostServerCxIrRunEndHostStateGid)
	}
}

func cxIrRunExitCodeRead(run *cxAbiHostServerCxIrRun, command cxabi.CxAbiCommandStructBytes) cxabi.CxAbiCommandStructErrorCode {
	if run.cxAbiHostServerCxIrRunStop == nil {
		return cxabi.CxAbiCommandStructErrorCodeCxIrRunNotStarted
	}
	if !run.cxAbiHostServerCxIrRunEnded {
		return cxabi.CxAbiCommandStructErrorCodeCxIrRunExitCodeReadWaiting
	}
	command.CxAbiCommandStructFieldWriteFon(CxAbiHostServerCxIrRunWaitForExitCodeOutputCxIrRunExitCodeOffset, int64(run.cxAbiHostServerCxIrRunExitCode))
	return cxabi.CxAbiCommandStructErrorCodeNone
}

// cxIrRunPrintedBytesRead returns a struct that is as long as the bytes it read.
func (server *CxAbiHostServerState) cxIrRunPrintedBytesRead(run *cxAbiHostServerCxIrRun, command cxabi.CxAbiCommandStructBytes) (cxabi.CxAbiCommandStructBytes, cxabi.CxAbiCommandStructErrorCode) {
	command = command[:CxAbiHostServerCxIrRunReadPrintedBytesOutputCxIrRunPrintedBytesReadOffset]
	binary.LittleEndian.PutUint32(command[cxabi.CxAbiCommandStructHeaderCommandStructByteCountOffset:], uint32(len(command)))
	position := command.CxAbiCommandStructFieldReadFof(CxAbiHostServerCxIrRunReadPrintedBytesInputCxIrRunPrintedFirstByteOffsetFromRunOutputStartOffset)
	byteCount := command.CxAbiCommandStructFieldReadFof(CxAbiHostServerCxIrRunReadPrintedBytesInputCxIrRunPrintedByteCountToReadOffset)
	command.CxAbiCommandStructFieldWriteFon(CxAbiHostServerCxIrRunReadPrintedBytesOutputCxIrRunPrintedByteCountReadOffset, 0)
	if run.cxAbiHostServerCxIrRunStop == nil {
		return command, cxabi.CxAbiCommandStructErrorCodeCxIrRunNotStarted
	}
	if position < 0 || byteCount < 0 || byteCount > int64(server.cxAbiHostServerStateOptions.CxAbiHostServerOptionsCommandStructByteCountMaximum-len(command)) {
		return command, cxabi.CxAbiCommandStructErrorCodeInputOutOfRange
	}
	printed := make([]byte, byteCount)
	printed = printed[:run.cxAbiHostServerCxIrRunPrinted.cxAbiHostServerPrintedBytesReadFof(position, printed)]
	command.CxAbiCommandStructFieldWriteFon(CxAbiHostServerCxIrRunReadPrintedBytesOutputCxIrRunPrintedByteCountReadOffset, int64(len(printed)))
	command = append(command, printed...)
	for len(command)%cxabi.CxAbiCommandStructFieldSizeBytes != 0 {
		command = append(command, 0)
	}
	binary.LittleEndian.PutUint32(command[cxabi.CxAbiCommandStructHeaderCommandStructByteCountOffset:], uint32(len(command)))
	return command, cxabi.CxAbiCommandStructErrorCodeNone
}
