package cxabi

// CxAbiLlmDecodeExecutor runs the decodes of one run and keeps times, failures and
// repeats to itself. Only CxAbiLlmDecodeExecutorAnswerWaitEndFon is called by other goroutines.
type CxAbiLlmDecodeExecutor interface {
	// CxAbiLlmDecodeExecutorDecodeStartFon starts the decode of contextTokens, which it may
	// keep, and returns at once.
	CxAbiLlmDecodeExecutorDecodeStartFon(decodeGid int64, contextTokens []int32)
	// CxAbiLlmDecodeExecutorAnswerReadFof returns the answer, false while there is none.
	CxAbiLlmDecodeExecutorAnswerReadFof(decodeGid int64) (CxAbiLlmDecodeAnswer, bool)
	// CxAbiLlmDecodeExecutorAnswerWaitFof returns when there is an answer or after
	// CxAbiLlmDecodeExecutorAnswerWaitEndFon.
	CxAbiLlmDecodeExecutorAnswerWaitFof(decodeGid int64)
	// CxAbiLlmDecodeExecutorDecodeRemoveFon drops the decode, answered or not.
	CxAbiLlmDecodeExecutorDecodeRemoveFon(decodeGid int64)
	// CxAbiLlmDecodeExecutorAnswerWaitEndFon ends this wait and every later one.
	CxAbiLlmDecodeExecutorAnswerWaitEndFon()
}
