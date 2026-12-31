package cxabihostoperatingsystem

import (
	"math"
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
)

// clockMonotonicNanosecondsWait starts a wait on the monotonic clock. The run
// ends it with CxAbiHostClockWaitBlockFon, or its caller waits for it.
func (host *CxAbiHostOperatingSystem) clockMonotonicNanosecondsWait(command cxabi.CxAbiCommandStructBytes) {
	waitNanoseconds := command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructClockMonotonicWaitNanosecondsInputClockMonotonicNanosecondsToWaitOffset)
	host.cxAbiHostOperatingSystemWaitEndNanoseconds = 0
	if waitNanoseconds < 0 {
		command.CxAbiCommandStructErrorCodeWriteFon(cxabi.CxAbiCommandStructErrorCodeInputOutOfRange)
		return
	}
	if waitNanoseconds > 0 {
		now := time.Since(host.cxAbiHostOperatingSystemClockStart).Nanoseconds()
		host.cxAbiHostOperatingSystemWaitEndNanoseconds = now + min(waitNanoseconds, math.MaxInt64-now)
	}
}

// CxAbiHostClockWaitNanosecondsReadFof returns the rest of the wait.
func (host *CxAbiHostOperatingSystem) CxAbiHostClockWaitNanosecondsReadFof() int64 {
	if host.cxAbiHostOperatingSystemWaitEndNanoseconds == 0 {
		return 0
	}
	select {
	case <-host.cxAbiHostOperatingSystemWaitStopped:
		return 0
	default:
	}
	return max(0, host.cxAbiHostOperatingSystemWaitEndNanoseconds-time.Since(host.cxAbiHostOperatingSystemClockStart).Nanoseconds())
}

// CxAbiHostClockWaitBlockFon sleeps for the rest of the wait or until CxAbiHostClockWaitEndFon.
func (host *CxAbiHostOperatingSystem) CxAbiHostClockWaitBlockFon() {
	if nanoseconds := host.CxAbiHostClockWaitNanosecondsReadFof(); nanoseconds > 0 {
		timer := time.NewTimer(time.Duration(nanoseconds))
		select {
		case <-timer.C:
		case <-host.cxAbiHostOperatingSystemWaitStopped:
			timer.Stop()
		}
	}
	host.cxAbiHostOperatingSystemWaitEndNanoseconds = 0
}

// CxAbiHostClockWaitEndFon ends this wait and every later one.
func (host *CxAbiHostOperatingSystem) CxAbiHostClockWaitEndFon() {
	host.cxAbiHostOperatingSystemWaitStop()
}
