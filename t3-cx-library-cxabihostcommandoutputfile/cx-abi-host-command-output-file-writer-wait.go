package cxabihostcommandoutputfile

// The wait of a run with an output file is the wait of its inner host. A CxAbiHostCommandOutputFileReader has
// none, so a replay goes on at once.

// CxAbiHostClockWaitNanosecondsReadFof returns the rest of the wait.
func (host *CxAbiHostCommandOutputFileWriter) CxAbiHostClockWaitNanosecondsReadFof() int64 {
	if host.cxAbiHostCommandOutputFileWriterInnerWait == nil {
		return 0
	}
	return host.cxAbiHostCommandOutputFileWriterInnerWait.CxAbiHostClockWaitNanosecondsReadFof()
}

// CxAbiHostClockWaitBlockFon returns when the wait is over.
func (host *CxAbiHostCommandOutputFileWriter) CxAbiHostClockWaitBlockFon() {
	if host.cxAbiHostCommandOutputFileWriterInnerWait != nil {
		host.cxAbiHostCommandOutputFileWriterInnerWait.CxAbiHostClockWaitBlockFon()
	}
}

// CxAbiHostClockWaitEndFon ends this wait and every later one.
func (host *CxAbiHostCommandOutputFileWriter) CxAbiHostClockWaitEndFon() {
	if host.cxAbiHostCommandOutputFileWriterInnerWait != nil {
		host.cxAbiHostCommandOutputFileWriterInnerWait.CxAbiHostClockWaitEndFon()
	}
}

// CxAbiHostLlmDecodeOutputMissingCheckFon reports whether decodeGid names a decode without an output.
func (host *CxAbiHostCommandOutputFileWriter) CxAbiHostLlmDecodeOutputMissingCheckFon(decodeGid int64) bool {
	return host.cxAbiHostCommandOutputFileWriterInnerDecode != nil && host.cxAbiHostCommandOutputFileWriterInnerDecode.CxAbiHostLlmDecodeOutputMissingCheckFon(decodeGid)
}

// CxAbiHostLlmDecodeOutputWaitFon returns when there is an output or after CxAbiHostClockWaitEndFon.
func (host *CxAbiHostCommandOutputFileWriter) CxAbiHostLlmDecodeOutputWaitFon(decodeGid int64) {
	if host.cxAbiHostCommandOutputFileWriterInnerDecode != nil {
		host.cxAbiHostCommandOutputFileWriterInnerDecode.CxAbiHostLlmDecodeOutputWaitFon(decodeGid)
	}
}
