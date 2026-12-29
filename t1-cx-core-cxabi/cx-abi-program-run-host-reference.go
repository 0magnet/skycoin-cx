package cxabi

// CxAbiProgramRunHostReference names the state of one program run and the host
// that answers it. Both loops send commands through it, one at a time.
type CxAbiProgramRunHostReference struct {
	CxAbiProgramRunHostReferenceState *CxAbiProgramRunState
	cxAbiProgramRunHostReferenceHost  CxAbiHost
	// cxAbiProgramRunHostReferenceWaitHost is the host when it can wait, else nil.
	cxAbiProgramRunHostReferenceWaitHost CxAbiHostClockWait
	// cxAbiProgramRunHostReferenceDecodeHost is the host when it answers decodes, else nil.
	cxAbiProgramRunHostReferenceDecodeHost CxAbiHostLlmDecodeWait
}

// CxAbiProgramRunHostReferenceMakeFof starts a run that host answers.
func CxAbiProgramRunHostReferenceMakeFof(host CxAbiHost) *CxAbiProgramRunHostReference {
	waitHost, _ := host.(CxAbiHostClockWait)
	decodeHost, _ := host.(CxAbiHostLlmDecodeWait)
	return &CxAbiProgramRunHostReference{CxAbiProgramRunHostReferenceState: CxAbiHostProgramRunStateStartFon(host), cxAbiProgramRunHostReferenceHost: host, cxAbiProgramRunHostReferenceWaitHost: waitHost, cxAbiProgramRunHostReferenceDecodeHost: decodeHost}
}

// CxAbiProgramRunHostReferenceCommandStructSendFon runs command, the last one taken. memory is the memory
// of the program. False ends the program.
func (reference *CxAbiProgramRunHostReference) CxAbiProgramRunHostReferenceCommandStructSendFon(command CxAbiCommandStructBytes, memory []byte) bool {
	state := reference.CxAbiProgramRunHostReferenceState
	// The memory of a command holds its buffers or its tokens. Both have one size.
	var bufferMemory []byte
	memoryStart := state.CxAbiProgramRunStateBufferMemoryAddress
	if command.CxAbiCommandStructTypeCodeReadFof().CxAbiCommandStructTypeCodeLlmCheckFof() {
		memoryStart = state.CxAbiProgramRunStateLlmTokenMemoryAddress
	}
	if start := uint64(memoryStart); start != 0 && start+CxAbiBufferMemorySizeBytes <= uint64(len(memory)) {
		bufferMemory = memory[start : start+CxAbiBufferMemorySizeBytes : start+CxAbiBufferMemorySizeBytes]
	}
	if !command.CxAbiCommandStructTypeCodeReadFof().CxAbiCommandStructTypeCodeVariableSizeCheckFof() {
		return reference.cxAbiProgramRunHostReferenceHost.CxAbiHostCommandStructAnswerFon(command, bufferMemory)
	}
	for {
		command, found := state.cxAbiProgramRunStateRing.CxAbiCommandStructRingOldestTakeFon()
		if !found {
			return true
		}
		if !reference.cxAbiProgramRunHostReferenceHost.CxAbiHostCommandStructAnswerFon(command, bufferMemory) {
			return false
		}
	}
}
