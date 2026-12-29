package hostabillm

// CommandHostWaitNanosecondsRead returns the rest of the wait of the inner host.
func (host *LlmHost) CommandHostWaitNanosecondsRead() int64 {
	if host.llmHostInnerWait == nil {
		return 0
	}
	return host.llmHostInnerWait.CommandHostWaitNanosecondsRead()
}

// CommandHostWaitRun returns when the wait of the inner host is over.
func (host *LlmHost) CommandHostWaitRun() {
	if host.llmHostInnerWait != nil {
		host.llmHostInnerWait.CommandHostWaitRun()
	}
}

// CommandHostWaitEnd ends every wait, for a time and for an answer.
func (host *LlmHost) CommandHostWaitEnd() {
	if host.llmHostInnerWait != nil {
		host.llmHostInnerWait.CommandHostWaitEnd()
	}
	if host.llmHostDecodeExecutor != nil {
		host.llmHostDecodeExecutor.LlmDecodeExecutorWaitEnd()
	}
}

// CommandHostDecodeWaiting reports whether decodeGid names a decode without an answer.
func (host *LlmHost) CommandHostDecodeWaiting(decodeGid int64) bool {
	row := host.decodeRowOf(decodeGid)
	return row != nil && !host.decodeAnswerTake(decodeGid, row)
}

// CommandHostDecodeWaitRun returns when there is an answer or after CommandHostWaitEnd.
func (host *LlmHost) CommandHostDecodeWaitRun(decodeGid int64) {
	if host.decodeRowOf(decodeGid) != nil {
		host.llmHostDecodeExecutor.LlmDecodeExecutorAnswerWait(decodeGid)
	}
}
