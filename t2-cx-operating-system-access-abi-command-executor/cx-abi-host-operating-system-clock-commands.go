package cxabihostoperatingsystem

import (
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
)

// clockMonotonicStart is the 0 of the monotonic clock of a new host.
func clockMonotonicStart() time.Time {
	return time.Now()
}

// clockMonotonicNanosecondsRead gives the time since the host started. It never
// goes back when somebody sets the clock of the computer.
func (host *CxAbiHostOperatingSystem) clockMonotonicNanosecondsRead(command cxabi.CxAbiCommandStructBytes) {
	command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructClockMonotonicReadNanosecondsOutputClockMonotonicNanosecondsSinceRunStartOffset, time.Since(host.cxAbiHostOperatingSystemClockStart).Nanoseconds())
}

// clockWallNanosecondsRead gives the time since 1970 UTC, as time.ClockWallReadNanosecondsSince1970.
func clockWallNanosecondsRead(command cxabi.CxAbiCommandStructBytes) {
	command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructClockWallReadNanosecondsOutputClockWallNanosecondsSince1970UtcOffset, time.Now().UnixNano())
}
