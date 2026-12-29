package cxabi

func (state *CxAbiHostState) stringCreate(command CxAbiCommandStructBytes) {
	text, inside := commandBytes(command, CxAbiCommandStructStringCreateBytesOffset, command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructStringCreateByteCountOffset))
	if !inside {
		command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeInputOutOfRange)
		return
	}
	gid, commandError := state.cxAbiHostStateStrings.CxAbiStringMngStringCreateFon(text)
	command.CxAbiCommandStructFieldWriteFon(CxAbiCommandStructStringCreateStringGidOffset, gid)
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
}

func (state *CxAbiHostState) stringReferenceRemove(command CxAbiCommandStructBytes) {
	command.CxAbiCommandStructErrorCodeWriteFon(state.cxAbiHostStateStrings.CxAbiStringMngReferenceRemoveFon(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructStringReferenceRemoveStringGidOffset)))
}

// commandBytes returns count bytes of command from offset on, false when the
// struct does not hold them.
func commandBytes(command CxAbiCommandStructBytes, offset int, count int64) ([]byte, bool) {
	if count < 0 || count > int64(len(command)-offset) {
		return nil, false
	}
	return command[offset : offset+int(count)], true
}
