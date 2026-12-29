package hostabi

// ProgramStateDecodeWaiting reports whether decode_tokens-read of decodeGid has to
// wait. The command must not run while it is true.
func (state *ProgramState) ProgramStateDecodeWaiting(decodeGid int64) bool {
	if state.programStateDecodeHost == nil || !state.programStateDecodeHost.CommandHostDecodeWaiting(decodeGid) {
		return false
	}
	state.programStateDecodeGid = decodeGid
	return true
}

// ProgramStateDecodeWaitRun returns when the decode of the last
// ProgramStateDecodeWaiting has an answer or after ProgramStateWaitEnd.
func (state *ProgramState) ProgramStateDecodeWaitRun() {
	if state.programStateDecodeHost != nil {
		state.programStateDecodeHost.CommandHostDecodeWaitRun(state.programStateDecodeGid)
	}
}
