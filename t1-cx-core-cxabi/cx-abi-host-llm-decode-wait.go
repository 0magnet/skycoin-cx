package cxabi

// CxAbiHostLlmDecodeWait is a CxAbiHost whose decode_tokens-read runs only once the
// answer is there. A replay has none, as its record holds every answer.
type CxAbiHostLlmDecodeWait interface {
	// CxAbiHostLlmDecodeAnswerMissingCheckFon reports whether decodeGid names a decode without an
	// answer. Any other gid does not wait, and its command gives the error.
	CxAbiHostLlmDecodeAnswerMissingCheckFon(decodeGid int64) bool
	// CxAbiHostLlmDecodeAnswerWaitFon returns when there is an answer or after
	// CxAbiHostClockWaitEndFon.
	CxAbiHostLlmDecodeAnswerWaitFon(decodeGid int64)
}
