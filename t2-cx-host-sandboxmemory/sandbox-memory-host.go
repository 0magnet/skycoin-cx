// Package sandboxmemory answers the commands of the CX host ABI and keeps
// everything in memory, docs/CxHostAbi.md. It reaches nothing of the computer.
package sandboxmemory

import (
	"math/rand/v2"

	sandbox "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-core-sandbox"
	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
)

// SandboxMemoryHost is the hostabi.CommandHost of one run. Its answers follow
// from its options and the commands before.
type SandboxMemoryHost struct {
	sandboxMemoryHostResources    hostabi.ResourceTables
	sandboxMemoryHostRandomSource *rand.ChaCha8
	// sandboxMemoryHostClockMonotonicNanoseconds is the monotonic clock. The wall
	// clock is always sandboxMemoryHostClockWallStartNanoseconds ahead of it.
	sandboxMemoryHostClockMonotonicNanoseconds int64
	sandboxMemoryHostClockWallStartNanoseconds int64
	sandboxMemoryHostClockReadStepNanoseconds  int64
}

// SandboxMemoryHostMake returns a host for one run. An option of 0 or below
// takes its default, but for the start of the wall clock.
func SandboxMemoryHostMake(options SandboxMemoryHostOptions) *SandboxMemoryHost {
	fileSystem := options.SandboxMemoryHostOptionsFileSystem
	if fileSystem == nil {
		fileSystem = sandbox.FileSystemMemoryMake()
	}
	fileCountMaximum, fileByteCountMaximum := options.SandboxMemoryHostOptionsFileCountMaximum, options.SandboxMemoryHostOptionsFileByteCountMaximum
	if fileCountMaximum <= 0 {
		fileCountMaximum = SandboxMemoryFileCountMaximumDefault
	}
	if fileByteCountMaximum <= 0 {
		fileByteCountMaximum = SandboxMemoryFileByteCountMaximumDefault
	}
	fileSystem.FileSystemMemoryLimitsSet(fileCountMaximum, fileByteCountMaximum)
	clockReadStepNanoseconds := options.SandboxMemoryHostOptionsClockReadStepNanoseconds
	if clockReadStepNanoseconds <= 0 {
		clockReadStepNanoseconds = SandboxMemoryClockReadStepNanosecondsDefault
	}
	return &SandboxMemoryHost{
		sandboxMemoryHostResources:                 hostabi.ResourceTables{ResourceTablesFileStore: &memoryFileStore{memoryFileStoreFileSystem: fileSystem}},
		sandboxMemoryHostRandomSource:              rand.NewChaCha8(options.SandboxMemoryHostOptionsRandomSeed),
		sandboxMemoryHostClockWallStartNanoseconds: options.SandboxMemoryHostOptionsClockWallStartNanoseconds,
		sandboxMemoryHostClockReadStepNanoseconds:  clockReadStepNanoseconds,
	}
}

// CommandHostRun answers command in place. It never ends the program.
func (host *SandboxMemoryHost) CommandHostRun(command hostabi.Command, bufferMemory []byte) bool {
	switch command.CommandTypeOf() {
	case hostabi.CommandTypeClockMonotonicNanosecondsRead:
		command.CommandFieldSet(hostabi.ClockMonotonicNanosecondsReadNanosecondsOffset, host.sandboxMemoryHostClockMonotonicNanoseconds)
		host.clockAdvance(host.sandboxMemoryHostClockReadStepNanoseconds)
	case hostabi.CommandTypeClockWallNanosecondsRead:
		command.CommandFieldSet(hostabi.ClockWallNanosecondsReadNanosecondsOffset, nanosecondsAdd(host.sandboxMemoryHostClockWallStartNanoseconds, host.sandboxMemoryHostClockMonotonicNanoseconds))
		host.clockAdvance(host.sandboxMemoryHostClockReadStepNanoseconds)
	case hostabi.CommandTypeClockMonotonicNanosecondsWait:
		host.clockMonotonicNanosecondsWait(command)
	case hostabi.CommandTypeRandomI64Generate:
		command.CommandFieldSet(hostabi.RandomI64GenerateNumberOffset, int64(host.sandboxMemoryHostRandomSource.Uint64()))
	default:
		host.sandboxMemoryHostResources.ResourceTablesCommandRun(command, bufferMemory)
	}
	return true
}
