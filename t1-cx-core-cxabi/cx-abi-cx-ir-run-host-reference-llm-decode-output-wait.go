package cxabi

// CxAbiCxIrRunHostReferenceLlmDecodeOutputMissingCheckFon reports whether a read of the
// tokens of decodeGid has to wait. The command must not run while it is true.
func (reference *CxAbiCxIrRunHostReference) CxAbiCxIrRunHostReferenceLlmDecodeOutputMissingCheckFon(decodeGid int64) bool {
	if reference.cxAbiCxIrRunHostReferenceDecodeHost == nil || !reference.cxAbiCxIrRunHostReferenceDecodeHost.CxAbiHostLlmDecodeOutputMissingCheckFon(decodeGid) {
		return false
	}
	reference.CxAbiCxIrRunHostReferenceState.cxAbiCxIrRunStateLlmDecodeGid = decodeGid
	return true
}

// CxAbiCxIrRunHostReferenceLlmDecodeOutputWaitFon returns when the decode of the last
// CxAbiCxIrRunHostReferenceLlmDecodeOutputMissingCheckFon has an output or after CxAbiCxIrRunHostReferenceClockWaitEndFon.
func (reference *CxAbiCxIrRunHostReference) CxAbiCxIrRunHostReferenceLlmDecodeOutputWaitFon() {
	if reference.cxAbiCxIrRunHostReferenceDecodeHost != nil {
		reference.cxAbiCxIrRunHostReferenceDecodeHost.CxAbiHostLlmDecodeOutputWaitFon(reference.CxAbiCxIrRunHostReferenceState.cxAbiCxIrRunStateLlmDecodeGid)
	}
}
