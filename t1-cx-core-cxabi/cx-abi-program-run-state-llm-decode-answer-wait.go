package cxabi

// CxAbiProgramRunStateLlmDecodeAnswerMissingCheckFon reports whether decode_tokens-read of decodeGid has to
// wait. The command must not run while it is true.
func (state *CxAbiProgramRunState) CxAbiProgramRunStateLlmDecodeAnswerMissingCheckFon(decodeGid int64) bool {
	if state.cxAbiProgramRunStateDecodeHost == nil || !state.cxAbiProgramRunStateDecodeHost.CxAbiHostLlmDecodeAnswerMissingCheckFon(decodeGid) {
		return false
	}
	state.cxAbiProgramRunStateDecodeGid = decodeGid
	return true
}

// CxAbiProgramRunStateLlmDecodeAnswerWaitFon returns when the decode of the last
// CxAbiProgramRunStateLlmDecodeAnswerMissingCheckFon has an answer or after CxAbiProgramRunStateClockWaitEndFon.
func (state *CxAbiProgramRunState) CxAbiProgramRunStateLlmDecodeAnswerWaitFon() {
	if state.cxAbiProgramRunStateDecodeHost != nil {
		state.cxAbiProgramRunStateDecodeHost.CxAbiHostLlmDecodeAnswerWaitFon(state.cxAbiProgramRunStateDecodeGid)
	}
}
