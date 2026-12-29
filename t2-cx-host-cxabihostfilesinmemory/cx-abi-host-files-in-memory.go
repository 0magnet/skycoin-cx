// Package cxabihostfilesinmemory answers the commands of the CX host ABI and keeps
// everything in memory, docs/CxHostAbi.md. It reaches nothing of the computer.
package cxabihostfilesinmemory

import (
	"math/rand/v2"

	sandbox "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-core-sandbox"
	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
)

// CxAbiHostFilesInMemory is the cxabi.CxAbiHost of one run. Its answers follow
// from its options and the commands before.
type CxAbiHostFilesInMemory struct {
	cxAbiHostFilesInMemoryResources    cxabi.CxAbiHostState
	cxAbiHostFilesInMemoryRandomSource *rand.ChaCha8
	// cxAbiHostFilesInMemoryClockMonotonicNanoseconds is the monotonic clock. The wall
	// clock is always cxAbiHostFilesInMemoryClockWallStartNanoseconds ahead of it.
	cxAbiHostFilesInMemoryClockMonotonicNanoseconds int64
	cxAbiHostFilesInMemoryClockWallStartNanoseconds int64
	cxAbiHostFilesInMemoryClockReadStepNanoseconds  int64
}

// CxAbiHostFilesInMemoryMakeFof returns a host for one run. An option of 0 or below
// takes its default, but for the start of the wall clock.
func CxAbiHostFilesInMemoryMakeFof(options CxAbiHostFilesInMemoryOptions) *CxAbiHostFilesInMemory {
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
	return &CxAbiHostFilesInMemory{
		cxAbiHostFilesInMemoryResources:                 cxabi.CxAbiHostState{CxAbiHostStateFileSystem: &cxAbiHostFilesInMemoryFileSystem{cxAbiHostFilesInMemoryFileSystemFileSystem: fileSystem}},
		cxAbiHostFilesInMemoryRandomSource:              rand.NewChaCha8(options.CxAbiHostFilesInMemoryOptionsRandomSeed),
		cxAbiHostFilesInMemoryClockWallStartNanoseconds: options.CxAbiHostFilesInMemoryOptionsClockWallStartNanoseconds,
		cxAbiHostFilesInMemoryClockReadStepNanoseconds:  clockReadStepNanoseconds,
	}
}

// CxAbiHostCommandStructAnswerFon answers command in place. It never ends the program.
func (host *CxAbiHostFilesInMemory) CxAbiHostCommandStructAnswerFon(command cxabi.CxAbiCommandStructBytes, bufferMemory []byte) bool {
	switch command.CxAbiCommandStructTypeCodeReadFof() {
	case cxabi.CxAbiCommandStructTypeCodeClockMonotonicNanosecondsRead:
		command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructClockMonotonicNanosecondsReadNanosecondsOffset, host.cxAbiHostFilesInMemoryClockMonotonicNanoseconds)
		host.clockAdvance(host.cxAbiHostFilesInMemoryClockReadStepNanoseconds)
	case cxabi.CxAbiCommandStructTypeCodeClockWallNanosecondsRead:
		command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructClockWallNanosecondsReadNanosecondsOffset, nanosecondsAdd(host.cxAbiHostFilesInMemoryClockWallStartNanoseconds, host.cxAbiHostFilesInMemoryClockMonotonicNanoseconds))
		host.clockAdvance(host.cxAbiHostFilesInMemoryClockReadStepNanoseconds)
	case cxabi.CxAbiCommandStructTypeCodeClockMonotonicNanosecondsWait:
		host.clockMonotonicNanosecondsWait(command)
	case cxabi.CxAbiCommandStructTypeCodeRandomI64Generate:
		command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructRandomI64GenerateNumberOffset, int64(host.cxAbiHostFilesInMemoryRandomSource.Uint64()))
	default:
		host.cxAbiHostFilesInMemoryResources.CxAbiHostStateCommandAnswerFon(command, bufferMemory)
	}
	return true
}
