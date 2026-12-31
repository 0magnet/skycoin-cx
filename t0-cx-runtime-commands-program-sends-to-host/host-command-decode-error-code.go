package hostcommand

// HostCommandDecodeErrorCode says why a command or a command result did not decode,
// see docs/ErrorHandling.md. 0 is no failure. Codes are never reused.
type HostCommandDecodeErrorCode uint32

const (
	HostCommandDecodeErrorCodeNone HostCommandDecodeErrorCode = 0
	// HostCommandDecodeErrorCodeTruncated: the input ends before the value does.
	HostCommandDecodeErrorCodeTruncated HostCommandDecodeErrorCode = 9001
	// HostCommandDecodeErrorCodeNotCanonical: a varint is longer than its value needs.
	HostCommandDecodeErrorCodeNotCanonical HostCommandDecodeErrorCode = 9002
	// HostCommandDecodeErrorCodeIntegerCount: the integer count is above 4 or ends in a zero integer.
	HostCommandDecodeErrorCodeIntegerCount HostCommandDecodeErrorCode = 9003
	// HostCommandDecodeErrorCodeTypeUnknown: the command kind is not in HostCommandTypeTable.
	HostCommandDecodeErrorCodeTypeUnknown HostCommandDecodeErrorCode = 9004
	// HostCommandDecodeErrorCodeResultCode: the result code is outside int32.
	HostCommandDecodeErrorCodeResultCode HostCommandDecodeErrorCode = 9014
)
