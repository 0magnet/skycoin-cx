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

// CxAbiHostClockWaitEndFon ends every wait, for a time and for an output.
func (host *CxAbiHostLlmServer) CxAbiHostClockWaitEndFon() {
	if host.cxAbiHostLlmServerInnerWait != nil {
		host.cxAbiHostLlmServerInnerWait.CxAbiHostClockWaitEndFon()
	}
	if host.cxAbiHostLlmServerDecodeExecutor != nil {
		host.cxAbiHostLlmServerDecodeExecutor.CxAbiLlmDecodeExecutorOutputWaitEndFon()
	}
}

// CxAbiHostLlmDecodeOutputMissingCheckFon reports whether decodeGid names a decode without an output.
func (host *CxAbiHostLlmServer) CxAbiHostLlmDecodeOutputMissingCheckFon(decodeGid int64) bool {
	row := host.cxAbiLlmDecodeFindFof(decodeGid)
	return row != nil && !host.decodeOutputTake(decodeGid, row)
}

// CxAbiHostLlmDecodeOutputWaitFon returns when there is an output or after CxAbiHostClockWaitEndFon.
func (host *CxAbiHostLlmServer) CxAbiHostLlmDecodeOutputWaitFon(decodeGid int64) {
	if host.cxAbiLlmDecodeFindFof(decodeGid) != nil {
		host.cxAbiHostLlmServerDecodeExecutor.CxAbiLlmDecodeExecutorOutputWaitFof(decodeGid)
	}
}
