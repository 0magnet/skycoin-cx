package cxabihostfilesinmemory

import (
	"math"

	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
)

// clockMonotonicNanosecondsWait moves the clocks to the end of the wait. The
// run goes on at once.
func (host *CxAbiHostFilesInMemory) clockMonotonicNanosecondsWait(command cxabi.CxAbiCommandStructBytes) {
	waitNanoseconds := command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructClockMonotonicNanosecondsWaitWaitNanosecondsOffset)
	if waitNanoseconds < 0 {
		command.CxAbiCommandStructErrorCodeWriteFon(cxabi.CxAbiCommandStructErrorCodeInputOutOfRange)
		return
	}
	host.clockAdvance(waitNanoseconds)
}

func (host *CxAbiHostFilesInMemory) clockAdvance(nanoseconds int64) {
	host.cxAbiHostFilesInMemoryClockMonotonicNanoseconds = nanosecondsAdd(host.cxAbiHostFilesInMemoryClockMonotonicNanoseconds, nanoseconds)
}

// nanosecondsAdd adds passed, not below 0, and stops at the largest i64, so a
// clock never goes back.
func nanosecondsAdd(nanoseconds int64, passed int64) int64 {
	if nanoseconds > math.MaxInt64-passed {
		return math.MaxInt64
	}
	return nanoseconds + passed
}
