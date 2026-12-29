package hostcommand

import (
	"encoding/binary"
	"math"
)

// HostCommandResult is what the provider answers.
type HostCommandResult struct {
	// HostCommandResultCode is 0 or the error code of the kind.
	HostCommandResultCode     int32
	HostCommandResultResource int64
	HostCommandResultIntegers [HostCommandIntegerCount]int64
	HostCommandResultBytes    []byte
}

// HostCommandResultEncodeFon appends the encoding of commandResult to buffer: the
// code as a zigzag varint, then the resource, the integers and the bytes as
// HostCommandEncodeFon writes them.
func HostCommandResultEncodeFon(buffer []byte, commandResult *HostCommandResult) []byte {
	buffer = binary.AppendVarint(buffer, int64(commandResult.HostCommandResultCode))
	buffer = binary.LittleEndian.AppendUint64(buffer, uint64(commandResult.HostCommandResultResource))
	buffer = commandIntegersAppend(buffer, &commandResult.HostCommandResultIntegers)
	return HostCommandByteStringEncodeFon(buffer, commandResult.HostCommandResultBytes)
}

// HostCommandResultDecodeFon reads the result HostCommandResultEncodeFon wrote at the
// start of input into commandResult and returns the bytes it used.
// HostCommandResultBytes points into input.
func HostCommandResultDecodeFon(input []byte, commandResult *HostCommandResult) (int, HostCommandDecodeErrorCode) {
	resultCode, position, code := commandVarintDecode(input)
	if code != HostCommandDecodeErrorCodeNone {
		return 0, code
	}
	if resultCode < math.MinInt32 || resultCode > math.MaxInt32 {
		return 0, HostCommandDecodeErrorCodeResultCode
	}
	if len(input) < position+8 {
		return 0, HostCommandDecodeErrorCodeTruncated
	}
	commandResult.HostCommandResultCode = int32(resultCode)
	commandResult.HostCommandResultResource = int64(binary.LittleEndian.Uint64(input[position:]))
	position += 8
	used, code := commandIntegersDecode(input[position:], &commandResult.HostCommandResultIntegers)
	if code != HostCommandDecodeErrorCodeNone {
		return 0, code
	}
	position += used
	commandResult.HostCommandResultBytes, used, code = HostCommandByteStringDecodeFof(input[position:])
	if code != HostCommandDecodeErrorCodeNone {
		return 0, code
	}
	return position + used, HostCommandDecodeErrorCodeNone
}
