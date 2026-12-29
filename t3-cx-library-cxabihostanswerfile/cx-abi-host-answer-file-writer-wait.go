package cxabihostanswerfile

// The wait of a recorded run is the wait of its inner host. A CxAbiHostAnswerFileReader has
// none, so a replay goes on at once.

// CxAbiHostClockWaitNanosecondsReadFof returns the rest of the wait.
func (host *CxAbiHostAnswerFileWriter) CxAbiHostClockWaitNanosecondsReadFof() int64 {
	if host.cxAbiHostAnswerFileWriterInnerWait == nil {
		return 0
	}
	return host.cxAbiHostAnswerFileWriterInnerWait.CxAbiHostClockWaitNanosecondsReadFof()
}

// CxAbiHostClockWaitBlockFon returns when the wait is over.
func (host *CxAbiHostAnswerFileWriter) CxAbiHostClockWaitBlockFon() {
	if host.cxAbiHostAnswerFileWriterInnerWait != nil {
		host.cxAbiHostAnswerFileWriterInnerWait.CxAbiHostClockWaitBlockFon()
	}
}

// CxAbiHostClockWaitEndFon ends this wait and every later one.
func (host *CxAbiHostAnswerFileWriter) CxAbiHostClockWaitEndFon() {
	if host.cxAbiHostAnswerFileWriterInnerWait != nil {
		host.cxAbiHostAnswerFileWriterInnerWait.CxAbiHostClockWaitEndFon()
	}
}

// CxAbiHostLlmDecodeAnswerMissingCheckFon reports whether decodeGid names a decode without an answer.
func (host *CxAbiHostAnswerFileWriter) CxAbiHostLlmDecodeAnswerMissingCheckFon(decodeGid int64) bool {
	return host.cxAbiHostAnswerFileWriterInnerDecode != nil && host.cxAbiHostAnswerFileWriterInnerDecode.CxAbiHostLlmDecodeAnswerMissingCheckFon(decodeGid)
}

// CxAbiHostLlmDecodeAnswerWaitFon returns when there is an answer or after CxAbiHostClockWaitEndFon.
func (host *CxAbiHostAnswerFileWriter) CxAbiHostLlmDecodeAnswerWaitFon(decodeGid int64) {
	if host.cxAbiHostAnswerFileWriterInnerDecode != nil {
		host.cxAbiHostAnswerFileWriterInnerDecode.CxAbiHostLlmDecodeAnswerWaitFon(decodeGid)
	}
}
