// Package cxabihostfilesinmemory answers the commands of the CX host ABI and keeps
// everything in memory, docs/CxHostAbi.md. It reaches nothing of the computer.
package cxabihostfilesinmemory

import (
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-core-sandbox"
	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
)

// CxAbiHostFilesInMemory is the cxabi.CxAbiHost of one environment. It holds no state,
// only the gid of it. Its answers follow from the options and the commands before.
type CxAbiHostFilesInMemory struct {
	cxAbiHostFilesInMemoryStates   *cxabi.CxAbiHostStateMng
	CxAbiHostFilesInMemoryStateGid cxabi.CxAbiHostStateGid
}

// CxAbiHostFilesInMemoryCreateFon makes a state of options in states and returns its host,
// false when states is full. An option of 0 or below takes its default, but for the
// start of the wall clock. The caller removes the state after the run.
func CxAbiHostFilesInMemoryCreateFon(states *cxabi.CxAbiHostStateMng, options CxAbiHostFilesInMemoryOptions) (*CxAbiHostFilesInMemory, bool) {
	gid := states.CxAbiHostStateCreateFon()
	state := states.CxAbiHostStateFindFof(gid)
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
	state.CxAbiHostStateClockWallStartNanoseconds = options.CxAbiHostFilesInMemoryOptionsClockWallStartNanoseconds
	state.CxAbiHostStateClockReadStepNanoseconds = clockReadStepNanoseconds
	return &CxAbiHostFilesInMemory{states, gid}, true
}

// CxAbiHostCommandStructAnswerFon answers command in place and never ends the program. After
// the state is removed every command gives CxAbiCommandStructErrorCodeCommandUnsupported.
func (host *CxAbiHostFilesInMemory) CxAbiHostCommandStructAnswerFon(command cxabi.CxAbiCommandStructBytes, bufferMemory []byte) bool {
	state := host.cxAbiHostFilesInMemoryStates.CxAbiHostStateFindFof(host.CxAbiHostFilesInMemoryStateGid)
	if state == nil {
		command.CxAbiCommandStructErrorCodeWriteFon(cxabi.CxAbiCommandStructErrorCodeCommandUnsupported)
		return true
	}
	state.CxAbiHostStateCommandAnswerFon(command, bufferMemory)
	return true
}

// CxAbiHostProgramRunStateStartFon keeps the state of the new run in the state of the
// environment.
func (host *CxAbiHostFilesInMemory) CxAbiHostProgramRunStateStartFon() *cxabi.CxAbiProgramRunState {
	state := host.cxAbiHostFilesInMemoryStates.CxAbiHostStateFindFof(host.CxAbiHostFilesInMemoryStateGid)
	if state == nil {
		return nil
	}
	state.CxAbiHostStateProgramRunState = cxabi.CxAbiProgramRunStateMakeFof()
	return state.CxAbiHostStateProgramRunState
}
