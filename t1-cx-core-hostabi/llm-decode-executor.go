package hostabi

// LlmDecodeExecutor runs the decodes of one run and keeps times, failures and
// repeats to itself. Only LlmDecodeExecutorWaitEnd is called by other goroutines.
type LlmDecodeExecutor interface {
	// LlmDecodeExecutorContextAdd starts the decode of contextTokens, which it may
	// keep, and returns at once.
	LlmDecodeExecutorContextAdd(decodeGid int64, contextTokens []int32)
	// LlmDecodeExecutorAnswerRead returns the answer, false while there is none.
	LlmDecodeExecutorAnswerRead(decodeGid int64) (LlmDecodeAnswer, bool)
	// LlmDecodeExecutorAnswerWait returns when there is an answer or after
	// LlmDecodeExecutorWaitEnd.
	LlmDecodeExecutorAnswerWait(decodeGid int64)
	// LlmDecodeExecutorContextRemove drops the decode, answered or not.
	LlmDecodeExecutorContextRemove(decodeGid int64)
	// LlmDecodeExecutorWaitEnd ends this wait and every later one.
	LlmDecodeExecutorWaitEnd()
}
