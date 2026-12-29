package cxabi

// CxAbiProgramRunStateClockWaitNanosecondsReadFof returns the rest of the wait that the last
// command started, 0 without one.
func (state *CxAbiProgramRunState) CxAbiProgramRunStateClockWaitNanosecondsReadFof() int64 {
	if state.cxAbiProgramRunStateWaitHost == nil {
		return 0
	}
	return state.cxAbiProgramRunStateWaitHost.CxAbiHostClockWaitNanosecondsReadFof()
}

// CxAbiProgramRunStateClockWaitBlockFon returns when the wait of the last command is over.
func (state *CxAbiProgramRunState) CxAbiProgramRunStateClockWaitBlockFon() {
	if state.cxAbiProgramRunStateWaitHost != nil {
		state.cxAbiProgramRunStateWaitHost.CxAbiHostClockWaitBlockFon()
	}
}

// CxAbiProgramRunStateClockWaitEndFon ends the wait of the run, for a stop of it. Any goroutine
// may call it.
func (state *CxAbiProgramRunState) CxAbiProgramRunStateClockWaitEndFon() {
	if state.cxAbiProgramRunStateWaitHost != nil {
		state.cxAbiProgramRunStateWaitHost.CxAbiHostClockWaitEndFon()
	}
}
