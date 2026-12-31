package cxabi

import "math"

func (state *CxAbiHostState) clockMonotonicNanosecondsRead(command CxAbiCommandStructBytes) {
	command.CxAbiCommandStructFieldWriteFon(CxAbiCommandStructClockMonotonicReadNanosecondsOutputClockMonotonicNanosecondsSinceRunStartOffset, state.CxAbiHostStateClockMonotonicNanoseconds)
	state.clockAdvance(state.CxAbiHostStateClockReadStepNanoseconds)
}

func (state *CxAbiHostState) clockWallNanosecondsRead(command CxAbiCommandStructBytes) {
	command.CxAbiCommandStructFieldWriteFon(CxAbiCommandStructClockWallReadNanosecondsOutputClockWallNanosecondsSince1970UtcOffset, nanosecondsAdd(state.CxAbiHostStateClockWallStartNanoseconds, state.CxAbiHostStateClockMonotonicNanoseconds))
	state.clockAdvance(state.CxAbiHostStateClockReadStepNanoseconds)
}

// clockMonotonicNanosecondsWait moves the clocks to the end of the wait. The
// run goes on at once.
func (state *CxAbiHostState) clockMonotonicNanosecondsWait(command CxAbiCommandStructBytes) {
	waitNanoseconds := command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructClockMonotonicWaitNanosecondsInputClockMonotonicNanosecondsToWaitOffset)
	if waitNanoseconds < 0 {
		command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeInputOutOfRange)
		return
	}
	state.clockAdvance(waitNanoseconds)
}

func (state *CxAbiHostState) clockAdvance(nanoseconds int64) {
	state.CxAbiHostStateClockMonotonicNanoseconds = nanosecondsAdd(state.CxAbiHostStateClockMonotonicNanoseconds, nanoseconds)
}

func (state *CxAbiHostState) randomI64Generate(command CxAbiCommandStructBytes) {
	command.CxAbiCommandStructFieldWriteFon(CxAbiCommandStructRandomNumberGenerateI64OutputRandomNumberI64Offset, int64(state.CxAbiHostStateRandomNumberGenerator.Uint64()))
}

// nanosecondsAdd adds passed, not below 0, and stops at the largest i64, so a
// clock never goes back.
func nanosecondsAdd(nanoseconds int64, passed int64) int64 {
	if nanoseconds > math.MaxInt64-passed {
		return math.MaxInt64
	}
	return nanoseconds + passed
}
