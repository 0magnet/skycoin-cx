package cxabi

// CxAbiProgramRunHostReferenceClockWaitNanosecondsReadFof returns the rest of the wait that the last
// command started, 0 without one.
func (reference *CxAbiProgramRunHostReference) CxAbiProgramRunHostReferenceClockWaitNanosecondsReadFof() int64 {
	if reference.cxAbiProgramRunHostReferenceWaitHost == nil {
		return 0
	}
	return reference.cxAbiProgramRunHostReferenceWaitHost.CxAbiHostClockWaitNanosecondsReadFof()
}

// CxAbiProgramRunHostReferenceClockWaitBlockFon returns when the wait of the last command is over.
func (reference *CxAbiProgramRunHostReference) CxAbiProgramRunHostReferenceClockWaitBlockFon() {
	if reference.cxAbiProgramRunHostReferenceWaitHost != nil {
		reference.cxAbiProgramRunHostReferenceWaitHost.CxAbiHostClockWaitBlockFon()
	}
}

// CxAbiProgramRunHostReferenceClockWaitEndFon ends the wait of the run, for a stop of it. Any goroutine
// may call it.
func (reference *CxAbiProgramRunHostReference) CxAbiProgramRunHostReferenceClockWaitEndFon() {
	if reference.cxAbiProgramRunHostReferenceWaitHost != nil {
		reference.cxAbiProgramRunHostReferenceWaitHost.CxAbiHostClockWaitEndFon()
	}
}
