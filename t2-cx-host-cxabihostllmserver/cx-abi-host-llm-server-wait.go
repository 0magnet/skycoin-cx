package cxabihostllmserver

// CxAbiHostClockWaitNanosecondsReadFof returns the rest of the wait of the inner host.
func (host *CxAbiHostLlmServer) CxAbiHostClockWaitNanosecondsReadFof() int64 {
	if host.cxAbiHostLlmServerInnerWait == nil {
		return 0
	}
	return host.cxAbiHostLlmServerInnerWait.CxAbiHostClockWaitNanosecondsReadFof()
}

// CxAbiHostClockWaitBlockFon returns when the wait of the inner host is over.
func (host *CxAbiHostLlmServer) CxAbiHostClockWaitBlockFon() {
	if host.cxAbiHostLlmServerInnerWait != nil {
		host.cxAbiHostLlmServerInnerWait.CxAbiHostClockWaitBlockFon()
	}
}

// CxAbiHostClockWaitEndFon ends every wait, for a time and for an answer.
func (host *CxAbiHostLlmServer) CxAbiHostClockWaitEndFon() {
	if host.cxAbiHostLlmServerInnerWait != nil {
		host.cxAbiHostLlmServerInnerWait.CxAbiHostClockWaitEndFon()
	}
	if host.cxAbiHostLlmServerDecodeExecutor != nil {
		host.cxAbiHostLlmServerDecodeExecutor.CxAbiLlmDecodeExecutorAnswerWaitEndFon()
	}
}

// CxAbiHostLlmDecodeAnswerMissingCheckFon reports whether decodeGid names a decode without an answer.
func (host *CxAbiHostLlmServer) CxAbiHostLlmDecodeAnswerMissingCheckFon(decodeGid int64) bool {
	row := host.cxAbiLlmDecodeFindFof(decodeGid)
	return row != nil && !host.decodeAnswerTake(decodeGid, row)
}

// CxAbiHostLlmDecodeAnswerWaitFon returns when there is an answer or after CxAbiHostClockWaitEndFon.
func (host *CxAbiHostLlmServer) CxAbiHostLlmDecodeAnswerWaitFon(decodeGid int64) {
	if host.cxAbiLlmDecodeFindFof(decodeGid) != nil {
		host.cxAbiHostLlmServerDecodeExecutor.CxAbiLlmDecodeExecutorAnswerWaitFof(decodeGid)
	}
}
