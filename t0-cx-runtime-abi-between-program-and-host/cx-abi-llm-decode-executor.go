package cxabi

// CxAbiLlmDecodeExecutor runs the decodes of one run and keeps times, failures and
// repeats to itself. Only CxAbiLlmDecodeExecutorOutputWaitEndFon is called by other goroutines.
type CxAbiLlmDecodeExecutor interface {
	// CxAbiLlmDecodeExecutorDecodeStartFon starts the decode of contextTokens, which it may
	// keep, and returns at once.
	CxAbiLlmDecodeExecutorDecodeStartFon(decodeGid int64, contextTokens []int32)
	// CxAbiLlmDecodeExecutorOutputReadFof returns the output, false while there is none.
	CxAbiLlmDecodeExecutorOutputReadFof(decodeGid int64) (CxAbiLlmDecodeOutput, bool)
	// CxAbiLlmDecodeExecutorOutputWaitFof returns when there is an output or after
	// CxAbiLlmDecodeExecutorOutputWaitEndFon.
	CxAbiLlmDecodeExecutorOutputWaitFof(decodeGid int64)
	// CxAbiLlmDecodeExecutorDecodeRemoveFon drops the decode, with or without an output.
	CxAbiLlmDecodeExecutorDecodeRemoveFon(decodeGid int64)
	// CxAbiLlmDecodeExecutorOutputWaitEndFon ends this wait and every later one.
	CxAbiLlmDecodeExecutorOutputWaitEndFon()
}
