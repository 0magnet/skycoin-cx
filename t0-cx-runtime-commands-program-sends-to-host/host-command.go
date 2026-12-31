package hostcommand

import (
	"encoding/binary"
)

// HostCommand is one action a program asks of its host. It has one fixed shape
// for every kind, so an opcode fills a HostCommand the program keeps and the vm
// allocates nothing.
type HostCommand struct {
	HostCommandTypeCode HostCommandTypeCode
	// HostCommandResource is the library resource handle, 0 when none.
	HostCommandResource int64
	// HostCommandIntegers are flags, sizes, ports, timeouts or coordinates.
	HostCommandIntegers [HostCommandIntegerCount]int64
	// HostCommandBytes is a path, payload, script or host name.
	HostCommandBytes []byte
	// HostCommandTarget, when it holds the count of a HostCommandTypeCodeFileRead, takes the
	// bytes in place of a buffer of the provider. It is not encoded.
	HostCommandTarget []byte
}

// HostCommandEncodeFon appends the encoding of command to buffer, docs/Sandbox.md
// section 2: the kind as little endian u16, the resource as little endian
// i64, the count of integers up to the last nonzero one as a uvarint, each
// integer as a zigzag varint, and the bytes with a uvarint length. It
// allocates nothing when buffer has room.
func HostCommandEncodeFon(buffer []byte, command *HostCommand) []byte {
	buffer = binary.LittleEndian.AppendUint16(buffer, uint16(command.HostCommandTypeCode))
	buffer = binary.LittleEndian.AppendUint64(buffer, uint64(command.HostCommandResource))
	buffer = commandIntegersAppend(buffer, &command.HostCommandIntegers)
	return HostCommandByteStringEncodeFon(buffer, command.HostCommandBytes)
}

// HostCommandDecodeFon reads the command HostCommandEncodeFon wrote at the start of
// input into command and returns the bytes it used. HostCommandBytes points
// into input. Only the one encoding HostCommandEncodeFon writes is accepted.
func HostCommandDecodeFon(input []byte, command *HostCommand) (int, HostCommandDecodeErrorCode) {
	if len(input) < 10 {
		return 0, HostCommandDecodeErrorCodeTruncated
	}
	kind := HostCommandTypeCode(binary.LittleEndian.Uint16(input))
	if _, found := HostCommandTypeTableRowFindFof(kind); !found {
		return 0, HostCommandDecodeErrorCodeTypeUnknown
	}
	command.HostCommandTypeCode = kind
	command.HostCommandResource = int64(binary.LittleEndian.Uint64(input[2:]))
	position := 10
	used, code := commandIntegersDecode(input[position:], &command.HostCommandIntegers)
	if code != HostCommandDecodeErrorCodeNone {
		return 0, code
	}
	position += used
	command.HostCommandBytes, used, code = HostCommandByteStringDecodeFof(input[position:])
	if code != HostCommandDecodeErrorCodeNone {
		return 0, code
	}
	return position + used, HostCommandDecodeErrorCodeNone
}

// HostCommandByteStringEncodeFon appends the length of content as a uvarint and then
// content.
func HostCommandByteStringEncodeFon(buffer []byte, content []byte) []byte {
	buffer = binary.AppendUvarint(buffer, uint64(len(content)))
	return append(buffer, content...)
}

// HostCommandByteStringDecodeFof reads what HostCommandByteStringEncodeFon wrote. The content
// points into input and has no room past its end, so an append to it
// copies.
func HostCommandByteStringDecodeFof(input []byte) ([]byte, int, HostCommandDecodeErrorCode) {
	contentBytes, position, code := HostCommandUnsignedVarintDecodeFof(input)
	if code != HostCommandDecodeErrorCodeNone {
		return nil, 0, code
	}
	if contentBytes > uint64(len(input)-position) {
		return nil, 0, HostCommandDecodeErrorCodeTruncated
	}
	end := position + int(contentBytes)
	if contentBytes == 0 {
		return nil, end, HostCommandDecodeErrorCodeNone
	}
	return input[position:end:end], end, HostCommandDecodeErrorCodeNone
}

// HostCommandUnsignedVarintDecodeFof reads a uvarint and refuses one longer than its
// integer needs, so every integer has one encoding.
func HostCommandUnsignedVarintDecodeFof(input []byte) (uint64, int, HostCommandDecodeErrorCode) {
	unsignedInteger, used := binary.Uvarint(input)
	if used == 0 {
		return 0, 0, HostCommandDecodeErrorCodeTruncated
	}
	if used < 0 || used != commandUvarintSize(unsignedInteger) {
		return 0, 0, HostCommandDecodeErrorCodeNotCanonical
	}
	return unsignedInteger, used, HostCommandDecodeErrorCodeNone
}
