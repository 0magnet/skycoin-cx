package ast

import "github.com/skycoin/skycoin-cx/t2-cx-core-runstate"

// ProgramDecodeWaitRun waits in place until the decode of decodeGid has an answer.
// It returns false when the host stopped the run before that.
func (prgrm *CXProgram) ProgramDecodeWaitRun(decodeGid int64) bool {
	reference := prgrm.ProgramCxAbiProgramRunHostReference
	if reference == nil || !reference.CxAbiProgramRunHostReferenceLlmDecodeAnswerMissingCheckFon(decodeGid) {
		return true
	}
	previous := prgrm.CxRunState.CxRunStateCodeSet(runstate.CxRunStateCodeDecodeAnswerWait)
	defer prgrm.CxRunState.CxRunStateCodeSet(previous)
	for reference.CxAbiProgramRunHostReferenceLlmDecodeAnswerMissingCheckFon(decodeGid) {
		if prgrm.ProgramStopRequested.Load() {
			return false
		}
		reference.CxAbiProgramRunHostReferenceLlmDecodeAnswerWaitFon()
	}
	return true
}
