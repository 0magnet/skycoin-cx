// Package cxabihostoperatingsystem executes the commands of the CX host ABI for a live run,
// docs/CxHostAbi.md. Each system has its own file.
package cxabihostoperatingsystem

import (
	"io"
	"sync"
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-runtime-commands-program-sends-to-host"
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
// fileProviderOf it has no files, without standardInputOf no input, and without randomBitsNext its
// numbers are unseeded.
func CxAbiHostOperatingSystemMakeFof(fileProviderOf func() hostcommand.HostCommandExecutor, standardInputOf func() io.Reader, randomBitsNext func() uint64) *CxAbiHostOperatingSystem {
	stopped := make(chan struct{})
	host := &CxAbiHostOperatingSystem{cxAbiHostOperatingSystemRandomBitsNext: randomBitsNext, cxAbiHostOperatingSystemClockStart: clockMonotonicStart(), cxAbiHostOperatingSystemWaitStopped: stopped, cxAbiHostOperatingSystemWaitStop: sync.OnceFunc(func() { close(stopped) })}
	if fileProviderOf != nil {
		host.cxAbiHostOperatingSystemResources.CxAbiHostStateFileSystem = &cxAbiHostOperatingSystemFileSystem{cxAbiHostOperatingSystemFileSystemProviderOf: fileProviderOf}
	}
	if standardInputOf != nil {
		host.cxAbiHostOperatingSystemResources.CxAbiHostStateStandardInput = cxabi.CxAbiHostStandardInputReader{CxAbiHostStandardInputReaderOf: standardInputOf}
	}
	return host
}

// CxAbiHostCommandExecuteFon executes command in place. A live host never ends the program.
func (host *CxAbiHostOperatingSystem) CxAbiHostCommandExecuteFon(command cxabi.CxAbiCommandStructBytes, bufferMemory []byte) bool {
	switch command.CxAbiCommandStructTypeCodeReadFof() {
	case cxabi.CxAbiCommandStructTypeCodeClockMonotonicReadNanoseconds:
		host.clockMonotonicNanosecondsRead(command)
	case cxabi.CxAbiCommandStructTypeCodeRandomNumberGenerateI64:
		host.randomI64Generate(command)
	case cxabi.CxAbiCommandStructTypeCodeClockMonotonicWaitNanoseconds:
		host.clockMonotonicNanosecondsWait(command)
	case cxabi.CxAbiCommandStructTypeCodeClockWallReadNanoseconds:
		clockWallNanosecondsRead(command)
	default:
		host.cxAbiHostOperatingSystemResources.CxAbiHostStateCommandExecuteFon(command, bufferMemory)
	}
	return true
}
