package cxabi

// CxAbiCxIrRunHostReferenceClockWaitNanosecondsReadFof returns the rest of the wait that the last
// command started, 0 without one.
func (reference *CxAbiCxIrRunHostReference) CxAbiCxIrRunHostReferenceClockWaitNanosecondsReadFof() int64 {
	if reference.cxAbiCxIrRunHostReferenceWaitHost == nil {
		return 0
	}
	return reference.cxAbiCxIrRunHostReferenceWaitHost.CxAbiHostClockWaitNanosecondsReadFof()
}

// CxAbiCxIrRunHostReferenceClockWaitBlockFon returns when the wait of the last command is over.
func (reference *CxAbiCxIrRunHostReference) CxAbiCxIrRunHostReferenceClockWaitBlockFon() {
	if reference.cxAbiCxIrRunHostReferenceWaitHost != nil {
		reference.cxAbiCxIrRunHostReferenceWaitHost.CxAbiHostClockWaitBlockFon()
	}
}

// CxAbiCxIrRunHostReferenceClockWaitEndFon ends the wait of the run, for a stop of it. Any goroutine
// may call it.
func (reference *CxAbiCxIrRunHostReference) CxAbiCxIrRunHostReferenceClockWaitEndFon() {
	if reference.cxAbiCxIrRunHostReferenceWaitHost != nil {
		reference.cxAbiCxIrRunHostReferenceWaitHost.CxAbiHostClockWaitEndFon()
	}
}
