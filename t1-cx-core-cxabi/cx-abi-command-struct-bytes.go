package cxabi

import "encoding/binary"

// The header of a command struct. Flags are always 0.
const (
	CxAbiCommandStructHeaderCommandStructByteCountOffset  = 0
	CxAbiCommandStructHeaderTypeCodeOffset                = 4
	CxAbiCommandStructHeaderCommandReservedZeroBitsOffset = 6
	CxAbiCommandStructHeaderOutputErrorCodeOffset         = 8
	CxAbiCommandStructHeaderSizeBytes                     = 16
	CxAbiCommandStructFieldSizeBytes                      = 8
	cxAbiCommandStructAlignmentMinusOne                   = 7
)

// CxAbiCommandStructBytes is one command struct where it lies in the ring. The host reads the
// inputs and writes the outputs there, so nothing is copied.
type CxAbiCommandStructBytes []byte

// CxAbiCommandStructTypeCodeReadFof returns the type in the header.
func (command CxAbiCommandStructBytes) CxAbiCommandStructTypeCodeReadFof() CxAbiCommandStructTypeCode {
	return CxAbiCommandStructTypeCode(binary.LittleEndian.Uint16(command[CxAbiCommandStructHeaderTypeCodeOffset:]))
}

// CxAbiCommandStructErrorCodeReadFof returns the error in the header, 0 for success.
func (command CxAbiCommandStructBytes) CxAbiCommandStructErrorCodeReadFof() CxAbiCommandStructErrorCode {
	return CxAbiCommandStructErrorCode(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructHeaderOutputErrorCodeOffset))
}

// CxAbiCommandStructErrorCodeWriteFon writes the error in the header.
func (command CxAbiCommandStructBytes) CxAbiCommandStructErrorCodeWriteFon(commandError CxAbiCommandStructErrorCode) {
	command.CxAbiCommandStructFieldWriteFon(CxAbiCommandStructHeaderOutputErrorCodeOffset, int64(commandError))
}

// CxAbiCommandStructFieldReadFof returns the i64 at offset, one of the offsets of
// cx-abi-command-struct-offsets_gen.go.
func (command CxAbiCommandStructBytes) CxAbiCommandStructFieldReadFof(offset int) int64 {
	return int64(binary.LittleEndian.Uint64(command[offset:]))
}

// CxAbiCommandStructFieldWriteFon writes the i64 at offset.
func (command CxAbiCommandStructBytes) CxAbiCommandStructFieldWriteFon(offset int, field int64) {
	binary.LittleEndian.PutUint64(command[offset:], uint64(field))
}

// CxAbiCommandStructOutputBytesReadFof returns the bytes that the host wrote after the fields,
// none for a command whose bytes are an input.
func (command CxAbiCommandStructBytes) CxAbiCommandStructOutputBytesReadFof() []byte {
	var count int64
	switch command.CxAbiCommandStructTypeCodeReadFof() {
	case CxAbiCommandStructTypeCodeByteBufferReadBytesToCommandStruct:
		if command.CxAbiCommandStructErrorCodeReadFof() == CxAbiCommandStructErrorCodeNone {
			count = command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructByteBufferReadBytesToCommandStructInputByteBufferByteCountToReadOffset)
		}
		content, _ := commandBytes(command, CxAbiCommandStructByteBufferReadBytesToCommandStructOutputByteBufferBytesReadOffset, count)
		return content
	case CxAbiCommandStructTypeCodeOsFileDescriptorReadBytesToCommandStruct:
		count = command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructOsFileDescriptorReadBytesToCommandStructOutputOsFileByteCountReadOffset)
		content, _ := commandBytes(command, CxAbiCommandStructOsFileDescriptorReadBytesToCommandStructOutputOsFileBytesReadOffset, count)
		return content
	case CxAbiCommandStructTypeCodeStandardInputReadBytesToCommandStruct:
		count = command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructStandardInputReadBytesToCommandStructOutputStandardInputByteCountReadOffset)
		content, _ := commandBytes(command, CxAbiCommandStructStandardInputReadBytesToCommandStructOutputStandardInputBytesReadOffset, count)
		return content
	}
	return nil
}
