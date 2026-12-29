package cxabi

import "encoding/binary"

// CxAbiBufferMemorySizeBytes is the size of cx_host_abi.buffer_memory, the global
// that holds the bytes of every buffer of a program.
const CxAbiBufferMemorySizeBytes = 1 << 20

// CxAbiCommandStructFixedSizeMaximumBytes is the size of the largest command of fixed size.
const CxAbiCommandStructFixedSizeMaximumBytes = 64

// CxAbiProgramRunState is the host ABI of one program run: its command structs and its
// host. Both loops run commands through it, one at a time.
type CxAbiProgramRunState struct {
	// cxAbiProgramRunStateCommand holds a command of fixed size. It is the first field, so
	// it starts at a multiple of 8.
	cxAbiProgramRunStateCommand [CxAbiCommandStructFixedSizeMaximumBytes]byte
	// cxAbiProgramRunStateRing holds the commands with bytes.
	cxAbiProgramRunStateRing CxAbiCommandStructRing
	cxAbiProgramRunStateHost CxAbiHost
	// cxAbiProgramRunStateWaitHost is cxAbiProgramRunStateHost when it can wait, else nil.
	cxAbiProgramRunStateWaitHost CxAbiHostClockWait
	// cxAbiProgramRunStateDecodeHost is cxAbiProgramRunStateHost when it answers decodes, else nil.
	cxAbiProgramRunStateDecodeHost CxAbiHostLlmDecodeWait
	cxAbiProgramRunStateDecodeGid  int64
	// CxAbiProgramRunStateBufferMemoryAddress is the address of buffer_memory in the
	// memory of the program.
	CxAbiProgramRunStateBufferMemoryAddress uint32
	// CxAbiProgramRunStateLlmTokenMemoryAddress is the address of token_memory, 0 without it.
	CxAbiProgramRunStateLlmTokenMemoryAddress uint32
}

// CxAbiProgramRunStateMakeFof returns the state of a run that host answers.
func CxAbiProgramRunStateMakeFof(host CxAbiHost, bufferMemoryStart uint32) *CxAbiProgramRunState {
	waitHost, _ := host.(CxAbiHostClockWait)
	decodeHost, _ := host.(CxAbiHostLlmDecodeWait)
	return &CxAbiProgramRunState{cxAbiProgramRunStateRing: CxAbiCommandStructRingMakeFof(CxAbiCommandStructRingSizeBytes), cxAbiProgramRunStateHost: host, cxAbiProgramRunStateWaitHost: waitHost, cxAbiProgramRunStateDecodeHost: decodeHost, CxAbiProgramRunStateBufferMemoryAddress: bufferMemoryStart}
}

// CxAbiProgramRunStateCommandStructReserveFon returns a struct with its header and cleared outputs,
// with room for bytesCount bytes after the fields, false when the ring has no
// room. The caller writes every input, as the struct may hold older ones.
func (state *CxAbiProgramRunState) CxAbiProgramRunStateCommandStructReserveFon(commandType CxAbiCommandStructTypeCode, bytesCount int) (CxAbiCommandStructBytes, bool) {
	index := commandType.CxAbiCommandStructTypeCodeTableIndexReadFof()
	sizeBytes := CxAbiCommandStructFixedSizeBytesTable[index]
	if commandType.CxAbiCommandStructTypeCodeVariableSizeCheckFof() {
		if bytesCount < 0 || bytesCount > CxAbiCommandStructRingSizeBytes {
			return nil, false
		}
		return state.cxAbiProgramRunStateRing.CxAbiCommandStructRingBytesReserveFon(commandType, sizeBytes+bytesCount)
	}
	command := CxAbiCommandStructBytes(state.cxAbiProgramRunStateCommand[:sizeBytes:sizeBytes])
	binary.LittleEndian.PutUint64(command[CxAbiCommandStructHeaderLengthOffset:], uint64(sizeBytes)|uint64(commandType)<<(8*CxAbiCommandStructHeaderTypeCodeOffset))
	command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeNone)
	for offset := CxAbiCommandStructHeaderSizeBytes + CxAbiCommandStructFieldSizeBytes*CxAbiCommandStructInputFieldCountTable[index]; offset < sizeBytes; offset += CxAbiCommandStructFieldSizeBytes {
		command.CxAbiCommandStructFieldWriteFon(offset, 0)
	}
	return command, true
}

// CxAbiProgramRunStateCommandStructSendFon runs command, the last one taken. memory is the memory
// of the program. False ends the program.
func (state *CxAbiProgramRunState) CxAbiProgramRunStateCommandStructSendFon(command CxAbiCommandStructBytes, memory []byte) bool {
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
		return state.cxAbiProgramRunStateHost.CxAbiHostCommandStructAnswerFon(command, bufferMemory)
	}
	for {
		command, found := state.cxAbiProgramRunStateRing.CxAbiCommandStructRingOldestTakeFon()
		if !found {
			return true
		}
		if !state.cxAbiProgramRunStateHost.CxAbiHostCommandStructAnswerFon(command, bufferMemory) {
			return false
		}
	}
}

// CxAbiProgramRunStateCommandStructReleaseFon frees the ring after the program read the outputs.
func (state *CxAbiProgramRunState) CxAbiProgramRunStateCommandStructReleaseFon() {
	state.cxAbiProgramRunStateRing.CxAbiCommandStructRingBytesReleaseFon()
}
