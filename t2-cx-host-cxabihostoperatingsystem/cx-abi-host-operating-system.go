// Package cxabihostoperatingsystem answers the commands of the CX host ABI for a live run,
// docs/CxHostAbi.md. Each system has its own file.
package cxabihostoperatingsystem

import (
	"sync"
	"time"

	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-core-hostcommand"
	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
)

// CxAbiHostOperatingSystem is the cxabi.CxAbiHost of a live run. It keeps the strings,
// buffers and open files of one program.
type CxAbiHostOperatingSystem struct {
	cxAbiHostOperatingSystemResources cxabi.CxAbiHostState
	// cxAbiHostOperatingSystemRandomBitsNext draws from the seeded source of the program, nil
	// takes the source of the process.
	cxAbiHostOperatingSystemRandomBitsNext func() uint64
	cxAbiHostOperatingSystemClockStart     time.Time
	// cxAbiHostOperatingSystemWaitEndNanoseconds is when the wait ends on the monotonic clock, 0
	// without one.
	cxAbiHostOperatingSystemWaitEndNanoseconds int64
	// cxAbiHostOperatingSystemWaitStopped is closed by cxAbiHostOperatingSystemWaitStop, which may run twice.
	cxAbiHostOperatingSystemWaitStopped chan struct{}
	cxAbiHostOperatingSystemWaitStop    func()
}

// CxAbiHostOperatingSystemMakeFof returns an empty host whose monotonic clock starts now. Without
// fileProviderOf it has no files, without randomBitsNext its numbers are unseeded.
func CxAbiHostOperatingSystemMakeFof(fileProviderOf func() hostcommand.Provider, randomBitsNext func() uint64) *CxAbiHostOperatingSystem {
	stopped := make(chan struct{})
	host := &CxAbiHostOperatingSystem{cxAbiHostOperatingSystemRandomBitsNext: randomBitsNext, cxAbiHostOperatingSystemClockStart: clockMonotonicStart(), cxAbiHostOperatingSystemWaitStopped: stopped, cxAbiHostOperatingSystemWaitStop: sync.OnceFunc(func() { close(stopped) })}
	if fileProviderOf != nil {
		host.cxAbiHostOperatingSystemResources.CxAbiHostStateFileSystem = &cxAbiHostOperatingSystemFileSystem{cxAbiHostOperatingSystemFileSystemProviderOf: fileProviderOf}
	}
	return host
}

// CxAbiHostCommandStructAnswerFon answers command in place. A live host never ends the program.
func (host *CxAbiHostOperatingSystem) CxAbiHostCommandStructAnswerFon(command cxabi.CxAbiCommandStructBytes, bufferMemory []byte) bool {
	switch command.CxAbiCommandStructTypeCodeReadFof() {
	case cxabi.CxAbiCommandStructTypeCodeClockMonotonicNanosecondsRead:
		host.clockMonotonicNanosecondsRead(command)
	case cxabi.CxAbiCommandStructTypeCodeRandomI64Generate:
		host.randomI64Generate(command)
	case cxabi.CxAbiCommandStructTypeCodeClockMonotonicNanosecondsWait:
		host.clockMonotonicNanosecondsWait(command)
	case cxabi.CxAbiCommandStructTypeCodeClockWallNanosecondsRead:
		clockWallNanosecondsRead(command)
	default:
		host.cxAbiHostOperatingSystemResources.CxAbiHostStateCommandAnswerFon(command, bufferMemory)
	}
	return true
}
