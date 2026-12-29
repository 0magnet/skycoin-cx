// Package hostabilive answers the commands of the CX host ABI for a live run,
// docs/CxHostAbi.md. Each system has its own file.
package hostabilive

import (
	"sync"
	"time"

	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-core-hostcommand"
	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
)

// LiveHost is the hostabi.CommandHost of a live run. It keeps the strings,
// buffers and open files of one program.
type LiveHost struct {
	liveHostResources hostabi.ResourceTables
	// liveHostRandomBitsNext draws from the seeded source of the program, nil
	// takes the source of the process.
	liveHostRandomBitsNext func() uint64
	liveHostClockStart     time.Time
	// liveHostWaitEndNanoseconds is when the wait ends on the monotonic clock, 0
	// without one.
	liveHostWaitEndNanoseconds int64
	// liveHostWaitStopped is closed by liveHostWaitStop, which may run twice.
	liveHostWaitStopped chan struct{}
	liveHostWaitStop    func()
}

// LiveHostMake returns an empty host whose monotonic clock starts now. Without
// fileProviderOf it has no files, without randomBitsNext its numbers are unseeded.
func LiveHostMake(fileProviderOf func() hostcommand.Provider, randomBitsNext func() uint64) *LiveHost {
	stopped := make(chan struct{})
	host := &LiveHost{liveHostRandomBitsNext: randomBitsNext, liveHostClockStart: clockMonotonicStart(), liveHostWaitStopped: stopped, liveHostWaitStop: sync.OnceFunc(func() { close(stopped) })}
	if fileProviderOf != nil {
		host.liveHostResources.ResourceTablesFileStore = &providerFileStore{providerFileStoreProviderOf: fileProviderOf}
	}
	return host
}

// CommandHostRun answers command in place. A live host never ends the program.
func (host *LiveHost) CommandHostRun(command hostabi.Command, bufferMemory []byte) bool {
	switch command.CommandTypeOf() {
	case hostabi.CommandTypeClockMonotonicNanosecondsRead:
		host.clockMonotonicNanosecondsRead(command)
	case hostabi.CommandTypeRandomI64Generate:
		host.randomI64Generate(command)
	case hostabi.CommandTypeClockMonotonicNanosecondsWait:
		host.clockMonotonicNanosecondsWait(command)
	case hostabi.CommandTypeClockWallNanosecondsRead:
		clockWallNanosecondsRead(command)
	default:
		host.liveHostResources.ResourceTablesCommandRun(command, bufferMemory)
	}
	return true
}
