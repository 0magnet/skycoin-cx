package cxabi

// CxAbiHostLlmDecodeWait is a CxAbiHost whose llm-decode_read-decoded-tokens runs only once the
// output is there. A replay has none, as its output file holds every output.
type CxAbiHostLlmDecodeWait interface {
	// CxAbiHostLlmDecodeOutputMissingCheckFon reports whether decodeGid names a decode without an
	// output. Any other gid does not wait, and its command gives the error.
	CxAbiHostLlmDecodeOutputMissingCheckFon(decodeGid int64) bool
	// CxAbiHostLlmDecodeOutputWaitFon returns when there is an output or after
	// CxAbiHostClockWaitEndFon.
	CxAbiHostLlmDecodeOutputWaitFon(decodeGid int64)
}
