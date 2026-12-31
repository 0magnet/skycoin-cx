package cxabi

import "encoding/binary"

// CxAbiBufferMemorySizeBytes is the size of cx_host_abi.byte_buffer_memory, the global
// that holds the bytes of every buffer of a program.
const CxAbiBufferMemorySizeBytes = 1 << 20

// CxAbiCommandStructFixedSizeMaximumBytes is the size of the largest command of fixed size.
const CxAbiCommandStructFixedSizeMaximumBytes = 64

// CxAbiCxIrRunState holds the command structs of one program run and the
// places of its memory that a host needs. It names no host.
type CxAbiCxIrRunState struct {
	// cxAbiCxIrRunStateCommand holds a command of fixed size. It is the first field, so
	// it starts at a multiple of 8.
	cxAbiCxIrRunStateCommand [CxAbiCommandStructFixedSizeMaximumBytes]byte
	// cxAbiCxIrRunStateRing holds the commands with bytes.
	cxAbiCxIrRunStateRing CxAbiCommandStructRing
	// cxAbiCxIrRunStateLlmDecodeGid is the decode that the run waits for.
	cxAbiCxIrRunStateLlmDecodeGid int64
	// CxAbiCxIrRunStateBufferMemoryAddress is the address of byte_buffer_memory in the
	// memory of the program, 0 without it.
	CxAbiCxIrRunStateBufferMemoryAddress uint32
	// CxAbiCxIrRunStateLlmTokenMemoryAddress is the address of token_memory, 0 without it.
	CxAbiCxIrRunStateLlmTokenMemoryAddress uint32
}

// CxAbiCxIrRunStateMakeFof returns the state of a run that sent no command yet.
func CxAbiCxIrRunStateMakeFof() *CxAbiCxIrRunState {
	return &CxAbiCxIrRunState{cxAbiCxIrRunStateRing: CxAbiCommandStructRingMakeFof(CxAbiCommandStructRingSizeBytes)}
}

// CxAbiCxIrRunStateCommandStructReserveFon returns a struct with its header and cleared outputs,
// with room for bytesCount bytes after the fields, false when the ring has no
// room. The caller writes every input, as the struct may hold older ones.
func (state *CxAbiCxIrRunState) CxAbiCxIrRunStateCommandStructReserveFon(commandType CxAbiCommandStructTypeCode, bytesCount int) (CxAbiCommandStructBytes, bool) {
	index := commandType.CxAbiCommandStructTypeCodeTableIndexReadFof()
	sizeBytes := CxAbiCommandStructFixedSizeBytesTable[index]
	if commandType.CxAbiCommandStructTypeCodeVariableSizeCheckFof() {
		if bytesCount < 0 || bytesCount > CxAbiCommandStructRingSizeBytes {
			return nil, false
		}
		return state.cxAbiCxIrRunStateRing.CxAbiCommandStructRingBytesReserveFon(commandType, sizeBytes+bytesCount)
	}
	command := CxAbiCommandStructBytes(state.cxAbiCxIrRunStateCommand[:sizeBytes:sizeBytes])
	binary.LittleEndian.PutUint64(command[CxAbiCommandStructHeaderCommandStructByteCountOffset:], uint64(sizeBytes)|uint64(commandType)<<(8*CxAbiCommandStructHeaderTypeCodeOffset))
	command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeNone)
	for offset := CxAbiCommandStructHeaderSizeBytes + CxAbiCommandStructFieldSizeBytes*CxAbiCommandStructInputFieldCountTable[index]; offset < sizeBytes; offset += CxAbiCommandStructFieldSizeBytes {
		command.CxAbiCommandStructFieldWriteFon(offset, 0)
	}
	return command, true
}

// CxAbiCxIrRunStateCommandStructReleaseFon frees the ring after the program read the outputs.
func (state *CxAbiCxIrRunState) CxAbiCxIrRunStateCommandStructReleaseFon() {
	state.cxAbiCxIrRunStateRing.CxAbiCommandStructRingBytesReleaseFon()
}
