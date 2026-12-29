package cxabi

// CxAbiCxIrRunHostReference names the state of one program run and the host
// that executes it. Both loops send commands through it, one at a time.
type CxAbiCxIrRunHostReference struct {
	CxAbiCxIrRunHostReferenceState *CxAbiCxIrRunState
	cxAbiCxIrRunHostReferenceHost  CxAbiHost
	// cxAbiCxIrRunHostReferenceWaitHost is the host when it can wait, else nil.
	cxAbiCxIrRunHostReferenceWaitHost CxAbiHostClockWait
	// cxAbiCxIrRunHostReferenceDecodeHost is the host when it executes decodes, else nil.
	cxAbiCxIrRunHostReferenceDecodeHost CxAbiHostLlmDecodeWait
}

// CxAbiCxIrRunHostReferenceMakeFon starts a run whose commands host executes.
func CxAbiCxIrRunHostReferenceMakeFon(host CxAbiHost) *CxAbiCxIrRunHostReference {
	waitHost, _ := host.(CxAbiHostClockWait)
	decodeHost, _ := host.(CxAbiHostLlmDecodeWait)
	return &CxAbiCxIrRunHostReference{CxAbiCxIrRunHostReferenceState: CxAbiHostCxIrRunStateStartFon(host), cxAbiCxIrRunHostReferenceHost: host, cxAbiCxIrRunHostReferenceWaitHost: waitHost, cxAbiCxIrRunHostReferenceDecodeHost: decodeHost}
}

// CxAbiCxIrRunHostReferenceCommandStructSendFon runs command, the last one taken. memory is the memory
// of the program. False ends the program.
func (reference *CxAbiCxIrRunHostReference) CxAbiCxIrRunHostReferenceCommandStructSendFon(command CxAbiCommandStructBytes, memory []byte) bool {
	state := reference.CxAbiCxIrRunHostReferenceState
	// The memory of a command holds its buffers or its tokens. Both have one size.
	var bufferMemory []byte
	memoryStart := state.CxAbiCxIrRunStateBufferMemoryAddress
	if command.CxAbiCommandStructTypeCodeReadFof().CxAbiCommandStructTypeCodeLlmCheckFof() {
		memoryStart = state.CxAbiCxIrRunStateLlmTokenMemoryAddress
	}
	if start := uint64(memoryStart); start != 0 && start+CxAbiBufferMemorySizeBytes <= uint64(len(memory)) {
		bufferMemory = memory[start : start+CxAbiBufferMemorySizeBytes : start+CxAbiBufferMemorySizeBytes]
	}
	if !command.CxAbiCommandStructTypeCodeReadFof().CxAbiCommandStructTypeCodeVariableSizeCheckFof() {
		return reference.cxAbiCxIrRunHostReferenceHost.CxAbiHostCommandExecuteFon(command, bufferMemory)
	}
	for {
		command, found := state.cxAbiCxIrRunStateRing.CxAbiCommandStructRingOldestTakeFon()
		if !found {
			return true
		}
		if !reference.cxAbiCxIrRunHostReferenceHost.CxAbiHostCommandExecuteFon(command, bufferMemory) {
			return false
		}
	}
}
