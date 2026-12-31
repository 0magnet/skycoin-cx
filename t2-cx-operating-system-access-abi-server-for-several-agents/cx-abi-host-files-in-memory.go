package cxabihostserver

// The files whose names start with cx-abi-host-files-in-memory execute the commands of the
// CX host ABI and keep everything in memory, docs/CxHostAbi.md. They reach nothing of the
// computer, which make check-hostseparation checks.

import (
	"io"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"
)

// CxAbiHostFilesInMemory is the cxabi.CxAbiHost of one environment. It holds no state,
// only the gid of it. Its outputs follow from the options and the commands before.
type CxAbiHostFilesInMemory struct {
	cxAbiHostFilesInMemoryStates   *cxabi.CxAbiHostStateMng
	CxAbiHostFilesInMemoryStateGid cxabi.CxAbiHostStateGid
}

// CxAbiHostFilesInMemoryCreateFon makes a state of options in states and returns its host,
// false when states is full. An option of 0 or below takes its default, but for the
// start of the wall clock. The caller removes the state after the run.
func CxAbiHostFilesInMemoryCreateFon(states *cxabi.CxAbiHostStateMng, options CxAbiHostFilesInMemoryOptions) (*CxAbiHostFilesInMemory, bool) {
	gid := states.CxAbiHostStateCreate()
	state := states.CxAbiHostStateFind(gid)
	if state == nil {
		return nil, false
	}
	fileSystem := options.CxAbiHostFilesInMemoryOptionsFileSystem
	if fileSystem == nil {
		fileSystem = sandbox.FileSystemMemoryMake()
	}
	fileCountMaximum, fileByteCountMaximum := options.CxAbiHostFilesInMemoryOptionsFileCountMaximum, options.CxAbiHostFilesInMemoryOptionsFileByteCountMaximum
	if fileCountMaximum <= 0 {
		fileCountMaximum = CxAbiHostFilesInMemoryFileCountMaximumDefault
	}
	if fileByteCountMaximum <= 0 {
		fileByteCountMaximum = CxAbiHostFilesInMemoryFileByteCountMaximumDefault
	}
	fileSystem.FileSystemMemoryLimitsSet(fileCountMaximum, fileByteCountMaximum)
	clockReadStepNanoseconds := options.CxAbiHostFilesInMemoryOptionsClockReadStepNanoseconds
	if clockReadStepNanoseconds <= 0 {
		clockReadStepNanoseconds = CxAbiHostFilesInMemoryClockReadStepNanosecondsDefault
	}
	state.CxAbiHostStateFileSystem = &cxAbiHostFilesInMemoryFileSystem{cxAbiHostFilesInMemoryFileSystemFileSystem: fileSystem}
	state.CxAbiHostStateRandomNumberGenerator.Seed(options.CxAbiHostFilesInMemoryOptionsRandomSeed)
	state.CxAbiHostStateStandardInput = cxabi.CxAbiHostStandardInputReader{CxAbiHostStandardInputReaderOf: func() io.Reader { return options.CxAbiHostFilesInMemoryOptionsStandardInputReader }}
	state.CxAbiHostStateClockWallStartNanoseconds = options.CxAbiHostFilesInMemoryOptionsClockWallStartNanoseconds
	state.CxAbiHostStateClockReadStepNanoseconds = clockReadStepNanoseconds
	return &CxAbiHostFilesInMemory{states, gid}, true
}

// CxAbiHostCommandExecuteFon executes command in place and never ends the program. After
// the state is removed every command gives CxAbiCommandStructErrorCodeCommandUnsupported.
func (host *CxAbiHostFilesInMemory) CxAbiHostCommandExecuteFon(command cxabi.CxAbiCommandStructBytes, bufferMemory []byte) bool {
	state := host.cxAbiHostFilesInMemoryStates.CxAbiHostStateFind(host.CxAbiHostFilesInMemoryStateGid)
	if state == nil {
		command.CxAbiCommandStructErrorCodeWriteFon(cxabi.CxAbiCommandStructErrorCodeCommandUnsupported)
		return true
	}
	state.CxAbiHostStateCommandExecuteFon(command, bufferMemory)
	return true
}

// CxAbiHostCxIrRunStateStartFon keeps the state of the new run in the state of the
// environment.
func (host *CxAbiHostFilesInMemory) CxAbiHostCxIrRunStateStartFon() *cxabi.CxAbiCxIrRunState {
	state := host.cxAbiHostFilesInMemoryStates.CxAbiHostStateFind(host.CxAbiHostFilesInMemoryStateGid)
	if state == nil {
		return nil
	}
	state.CxAbiHostStateCxIrRunState = cxabi.CxAbiCxIrRunStateMakeFof()
	return state.CxAbiHostStateCxIrRunState
}
