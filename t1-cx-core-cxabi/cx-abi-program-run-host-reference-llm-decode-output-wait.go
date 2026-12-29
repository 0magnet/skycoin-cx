package cxabi

// CxAbiProgramRunHostReferenceLlmDecodeOutputMissingCheckFon reports whether a read of the
// tokens of decodeGid has to wait. The command must not run while it is true.
func (reference *CxAbiProgramRunHostReference) CxAbiProgramRunHostReferenceLlmDecodeOutputMissingCheckFon(decodeGid int64) bool {
	if reference.cxAbiProgramRunHostReferenceDecodeHost == nil || !reference.cxAbiProgramRunHostReferenceDecodeHost.CxAbiHostLlmDecodeOutputMissingCheckFon(decodeGid) {
		return false
	}
	reference.CxAbiProgramRunHostReferenceState.cxAbiProgramRunStateLlmDecodeGid = decodeGid
	return true
}

// CxAbiProgramRunHostReferenceLlmDecodeOutputWaitFon returns when the decode of the last
// CxAbiProgramRunHostReferenceLlmDecodeOutputMissingCheckFon has an output or after CxAbiProgramRunHostReferenceClockWaitEndFon.
func (reference *CxAbiProgramRunHostReference) CxAbiProgramRunHostReferenceLlmDecodeOutputWaitFon() {
	if reference.cxAbiProgramRunHostReferenceDecodeHost != nil {
		reference.cxAbiProgramRunHostReferenceDecodeHost.CxAbiHostLlmDecodeOutputWaitFon(reference.CxAbiProgramRunHostReferenceState.cxAbiProgramRunStateLlmDecodeGid)
	}
}
