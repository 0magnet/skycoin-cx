package sandboxmemory

import (
	"math"

	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
)

// clockMonotonicNanosecondsWait moves the clocks to the end of the wait. The
// run goes on at once.
func (host *SandboxMemoryHost) clockMonotonicNanosecondsWait(command hostabi.Command) {
	waitNanoseconds := command.CommandField(hostabi.ClockMonotonicNanosecondsWaitWaitNanosecondsOffset)
	if waitNanoseconds < 0 {
		command.CommandErrorSet(hostabi.CommandErrorRange)
		return
	}
	host.clockAdvance(waitNanoseconds)
}

func (host *SandboxMemoryHost) clockAdvance(nanoseconds int64) {
	host.sandboxMemoryHostClockMonotonicNanoseconds = nanosecondsAdd(host.sandboxMemoryHostClockMonotonicNanoseconds, nanoseconds)
}

// nanosecondsAdd adds passed, not below 0, and stops at the largest i64, so a
// clock never goes back.
func nanosecondsAdd(nanoseconds int64, passed int64) int64 {
	if nanoseconds > math.MaxInt64-passed {
		return math.MaxInt64
	}
	return nanoseconds + passed
}
