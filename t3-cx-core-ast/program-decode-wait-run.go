package ast

import "github.com/skycoin/skycoin-cx/t2-cx-core-runstate"

// ProgramDecodeWaitRun waits in place until the decode of decodeGid has an answer.
// It returns false when the host stopped the run before that.
func (prgrm *CXProgram) ProgramDecodeWaitRun(decodeGid int64) bool {
	state := prgrm.ProgramCxAbiProgramRunState
	if state == nil || !state.CxAbiProgramRunStateLlmDecodeAnswerMissingCheckFon(decodeGid) {
		return true
	}
	previous := prgrm.CxRunState.CxRunStateCodeSet(runstate.CxRunStateCodeDecodeAnswerWait)
	defer prgrm.CxRunState.CxRunStateCodeSet(previous)
	for state.CxAbiProgramRunStateLlmDecodeAnswerMissingCheckFon(decodeGid) {
		if prgrm.ProgramStopRequested.Load() {
			return false
		}
		state.CxAbiProgramRunStateLlmDecodeAnswerWaitFon()
	}
	return true
}
