package ast

import "github.com/skycoin/skycoin-cx/t2-cx-core-runstate"

// ProgramDecodeWaitRun waits in place until the decode of decodeGid has an output.
// It returns false when the host stopped the run before that.
func (prgrm *CXProgram) ProgramDecodeWaitRun(decodeGid int64) bool {
	reference := prgrm.ProgramCxAbiProgramRunHostReference
	if reference == nil || !reference.CxAbiProgramRunHostReferenceLlmDecodeOutputMissingCheckFon(decodeGid) {
		return true
	}
	previous := prgrm.CxRunState.CxRunStateCodeSet(runstate.CxRunStateCodeDecodeAnswerWait)
	defer prgrm.CxRunState.CxRunStateCodeSet(previous)
	for reference.CxAbiProgramRunHostReferenceLlmDecodeOutputMissingCheckFon(decodeGid) {
		if prgrm.ProgramStopRequested.Load() {
			return false
		}
		reference.CxAbiProgramRunHostReferenceLlmDecodeOutputWaitFon()
	}
	return true
}
