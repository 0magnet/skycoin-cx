package ast

import "github.com/skycoin/skycoin-cx/t2-cx-core-runstate"

// ProgramDecodeWaitRun waits in place until the decode of decodeGid has an output.
// It returns false when the host stopped the run before that.
func (prgrm *CXProgram) ProgramDecodeWaitRun(decodeGid int64) bool {
	reference := prgrm.ProgramRun.CxIrRunHostReference
	if reference == nil || !reference.CxAbiCxIrRunHostReferenceLlmDecodeOutputMissingCheckFon(decodeGid) {
		return true
	}
	previous := prgrm.ProgramRun.CxIrRunState.CxRunStateCodeSet(runstate.CxRunStateCodeDecodeAnswerWait)
	defer prgrm.ProgramRun.CxIrRunState.CxRunStateCodeSet(previous)
	for reference.CxAbiCxIrRunHostReferenceLlmDecodeOutputMissingCheckFon(decodeGid) {
		if prgrm.ProgramRun.CxIrRunStopRequested.Load() {
			return false
		}
		reference.CxAbiCxIrRunHostReferenceLlmDecodeOutputWaitFon()
	}
	return true
}
