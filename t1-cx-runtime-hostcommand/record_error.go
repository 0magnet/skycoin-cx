package hostcommand

import "fmt"

// RecordErrorCode says why a command or a record did not decode or verify,
// 9001 to 9499, see docs/ErrorHandling.md. 0 is no failure.
type RecordErrorCode uint32

const (
	RecordErrorCodeNone          RecordErrorCode = 0
	RecordErrorCodeTruncated     RecordErrorCode = 9001
	RecordErrorCodeNotCanonical  RecordErrorCode = 9002
	RecordErrorCodeIntegerCount  RecordErrorCode = 9003
	RecordErrorCodeKindUnknown   RecordErrorCode = 9004
	RecordErrorCodeMagic         RecordErrorCode = 9005
	RecordErrorCodeVersion       RecordErrorCode = 9006
	RecordErrorCodeClass         RecordErrorCode = 9007
	RecordErrorCodeSequence      RecordErrorCode = 9008
	RecordErrorCodeChainHash     RecordErrorCode = 9009
	RecordErrorCodeEnd           RecordErrorCode = 9010
	RecordErrorCodeSignature     RecordErrorCode = 9011
	RecordErrorCodeOutput        RecordErrorCode = 9012
	RecordErrorCodeMarker        RecordErrorCode = 9013
	RecordErrorCodeResultCode    RecordErrorCode = 9014
	RecordErrorCodeWriterEnded   RecordErrorCode = 9015
	RecordErrorCodeTrailingBytes RecordErrorCode = 9016
)

var recordErrorCodeText = map[RecordErrorCode]string{
	RecordErrorCodeTruncated:     "ends before the value does",
	RecordErrorCodeNotCanonical:  "a varint is longer than its value needs",
	RecordErrorCodeIntegerCount:  "the integer count is above 4 or ends in a zero integer",
	RecordErrorCodeKindUnknown:   "the command kind is not in CommandKindTable",
	RecordErrorCodeMagic:         "not a CX host command record",
	RecordErrorCodeVersion:       "a record format this cx does not read",
	RecordErrorCodeClass:         "the command class is not one of the four",
	RecordErrorCodeSequence:      "the entry sequence is out of order",
	RecordErrorCodeChainHash:     "the hash chain is broken",
	RecordErrorCodeEnd:           "the end of the record does not match its entries",
	RecordErrorCodeSignature:     "the head signature does not verify",
	RecordErrorCodeOutput:        "the record output failed",
	RecordErrorCodeMarker:        "an unknown part marker",
	RecordErrorCodeResultCode:    "the result code is outside int32",
	RecordErrorCodeWriterEnded:   "the record writer has ended",
	RecordErrorCodeTrailingBytes: "bytes follow the end of the record",
}

// RecordErrorCodeText returns what code means.
func RecordErrorCodeText(code RecordErrorCode) string {
	if text, found := recordErrorCodeText[code]; found {
		return text
	}
	return "no failure"
}

// RecordError is a failure to decode, write or verify a record. Records
// come from files and peers, so failures are returned, see
// docs/ErrorHandling.md.
type RecordError struct {
	RecordErrorCode    RecordErrorCode
	RecordErrorOffset  int
	RecordErrorMessage string
}

// recordErrorNew returns a RecordError at offset with the text of code and
// a formatted detail.
func recordErrorNew(code RecordErrorCode, offset int, format string, arguments ...interface{}) *RecordError {
	message := RecordErrorCodeText(code)
	if format != "" {
		message += ": " + fmt.Sprintf(format, arguments...)
	}
	return &RecordError{RecordErrorCode: code, RecordErrorOffset: offset, RecordErrorMessage: fmt.Sprintf("byte %d: %s", offset, message)}
}
