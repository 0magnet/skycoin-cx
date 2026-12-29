package cxabi

// CxAbiProgramRunHostReferenceLlmDecodeAnswerMissingCheckFon reports whether decode_tokens-read of decodeGid has to
// wait. The command must not run while it is true.
func (reference *CxAbiProgramRunHostReference) CxAbiProgramRunHostReferenceLlmDecodeAnswerMissingCheckFon(decodeGid int64) bool {
	if reference.cxAbiProgramRunHostReferenceDecodeHost == nil || !reference.cxAbiProgramRunHostReferenceDecodeHost.CxAbiHostLlmDecodeAnswerMissingCheckFon(decodeGid) {
		return false
	}
	reference.CxAbiProgramRunHostReferenceState.cxAbiProgramRunStateLlmDecodeGid = decodeGid
	return true
}

// CxAbiProgramRunHostReferenceLlmDecodeAnswerWaitFon returns when the decode of the last
// CxAbiProgramRunHostReferenceLlmDecodeAnswerMissingCheckFon has an answer or after CxAbiProgramRunHostReferenceClockWaitEndFon.
func (reference *CxAbiProgramRunHostReference) CxAbiProgramRunHostReferenceLlmDecodeAnswerWaitFon() {
	if reference.cxAbiProgramRunHostReferenceDecodeHost != nil {
		reference.cxAbiProgramRunHostReferenceDecodeHost.CxAbiHostLlmDecodeAnswerWaitFon(reference.CxAbiProgramRunHostReferenceState.cxAbiProgramRunStateLlmDecodeGid)
	}
}
