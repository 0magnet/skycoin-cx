package cxabi

// CxAbiHostClockWait is a CxAbiHost whose clock-monotonic_nanoseconds-wait only
// starts the wait, so the run can return to its caller. A replay has none.
type CxAbiHostClockWait interface {
	// CxAbiHostClockWaitNanosecondsReadFof returns the rest of the wait, 0 when it is
	// over or was ended.
	CxAbiHostClockWaitNanosecondsReadFof() int64
	// CxAbiHostClockWaitBlockFon returns when the wait is over or was ended.
	CxAbiHostClockWaitBlockFon()
	// CxAbiHostClockWaitEndFon ends this wait and every later one. Any goroutine may
	// call it.
	CxAbiHostClockWaitEndFon()
}
