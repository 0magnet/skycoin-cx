package hostabi

// DecodeExecutor runs the decodes of one run and keeps times, failures and
// repeats to itself. Only DecodeExecutorWaitEnd is called by other goroutines.
type DecodeExecutor interface {
	// DecodeExecutorContextAdd starts the decode of contextTokens, which it may
	// keep, and returns at once.
	DecodeExecutorContextAdd(decodeGid int64, contextTokens []int32)
	// DecodeExecutorAnswerRead returns the answer, false while there is none.
	DecodeExecutorAnswerRead(decodeGid int64) (DecodeAnswer, bool)
	// DecodeExecutorAnswerWait returns when there is an answer or after
	// DecodeExecutorWaitEnd.
	DecodeExecutorAnswerWait(decodeGid int64)
	// DecodeExecutorContextRemove drops the decode, answered or not.
	DecodeExecutorContextRemove(decodeGid int64)
	// DecodeExecutorWaitEnd ends this wait and every later one.
	DecodeExecutorWaitEnd()
}
