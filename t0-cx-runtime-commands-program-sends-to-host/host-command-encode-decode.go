package hostcommand

import (
	"encoding/binary"
)

// HostCommandIntegerCount is the number of integer slots of a command and of a
// result.
const HostCommandIntegerCount = 4

// commandIntegersAppend appends the count of integers up to the last
// nonzero one and those integers.
func commandIntegersAppend(buffer []byte, integers *[HostCommandIntegerCount]int64) []byte {
	count := HostCommandIntegerCount
	for count > 0 && integers[count-1] == 0 {
		count--
	}
	buffer = append(buffer, byte(count))
	for _, integer := range integers[:count] {
		buffer = binary.AppendVarint(buffer, integer)
	}
	return buffer
}

// commandIntegersDecode reads what commandIntegersAppend wrote.
func commandIntegersDecode(input []byte, integers *[HostCommandIntegerCount]int64) (int, HostCommandDecodeErrorCode) {
	if len(input) == 0 {
		return 0, HostCommandDecodeErrorCodeTruncated
	}
	count := int(input[0])
	if count > HostCommandIntegerCount {
		return 0, HostCommandDecodeErrorCodeIntegerCount
	}
	*integers = [HostCommandIntegerCount]int64{}
	position := 1
	for index := 0; index < count; index++ {
		integer, used, code := commandVarintDecode(input[position:])
		if code != HostCommandDecodeErrorCodeNone {
			return 0, code
		}
		integers[index] = integer
		position += used
	}
	if count > 0 && integers[count-1] == 0 {
		return 0, HostCommandDecodeErrorCodeIntegerCount
	}
	return position, HostCommandDecodeErrorCodeNone
}

// commandVarintDecode reads a zigzag varint with the checks of
// HostCommandUnsignedVarintDecodeFof.
func commandVarintDecode(input []byte) (int64, int, HostCommandDecodeErrorCode) {
	zigzag, used, code := HostCommandUnsignedVarintDecodeFof(input)
	if code != HostCommandDecodeErrorCodeNone {
		return 0, 0, code
	}
	return int64(zigzag>>1) ^ -int64(zigzag&1), used, HostCommandDecodeErrorCodeNone
}

// commandUvarintSize returns the bytes binary.AppendUvarint writes for
// unsignedInteger.
func commandUvarintSize(unsignedInteger uint64) int {
	uvarintBytes := 1
	for unsignedInteger >= 0x80 {
		unsignedInteger >>= 7
		uvarintBytes++
	}
	return uvarintBytes
}
