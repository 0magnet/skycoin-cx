package cx

import (
	"sync"

	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
)

// decodeExecutorScripted answers the decodes in the order of its script. Each wait
// brings one answer more, and a wait after the last one lasts until
// LlmDecodeExecutorWaitEnd.
type decodeExecutorScripted struct {
	// decodeExecutorScriptedOrder holds numbers of decodes, 0 for the first added.
	decodeExecutorScriptedOrder []int
	// decodeExecutorScriptedError is the answer to a context that starts with 0.
	decodeExecutorScriptedError hostabi.CommandError
	decodeExecutorScriptedGids  []int64
	answers                     map[int64]hostabi.LlmDecodeAnswer
	contexts                    map[int64][]int32
	waitCount                   int
	removeCount                 int
	waitEnd                     chan struct{}
	waitEndOnce                 sync.Once
}

func decodeExecutorScriptedMake(order ...int) *decodeExecutorScripted {
	return &decodeExecutorScripted{decodeExecutorScriptedOrder: order, answers: map[int64]hostabi.LlmDecodeAnswer{}, contexts: map[int64][]int32{}, waitEnd: make(chan struct{})}
}

func (executor *decodeExecutorScripted) LlmDecodeExecutorContextAdd(decodeGid int64, contextTokens []int32) {
	executor.decodeExecutorScriptedGids = append(executor.decodeExecutorScriptedGids, decodeGid)
	executor.contexts[decodeGid] = contextTokens
}

func (executor *decodeExecutorScripted) LlmDecodeExecutorAnswerRead(decodeGid int64) (hostabi.LlmDecodeAnswer, bool) {
	answer, answered := executor.answers[decodeGid]
	return answer, answered
}

// LlmDecodeExecutorAnswerWait answers a context with its tokens backwards and their count.
func (executor *decodeExecutorScripted) LlmDecodeExecutorAnswerWait(int64) {
	executor.waitCount++
	if len(executor.decodeExecutorScriptedOrder) == 0 {
		<-executor.waitEnd
		return
	}
	decodeGid := executor.decodeExecutorScriptedGids[executor.decodeExecutorScriptedOrder[0]]
	executor.decodeExecutorScriptedOrder = executor.decodeExecutorScriptedOrder[1:]
	contextTokens := executor.contexts[decodeGid]
	if contextTokens[0] == 0 {
		executor.answers[decodeGid] = hostabi.LlmDecodeAnswer{LlmDecodeAnswerError: executor.decodeExecutorScriptedError}
		return
	}
	tokens := []int32{int32(len(contextTokens))}
	for index := range contextTokens {
		tokens = append(tokens, contextTokens[len(contextTokens)-1-index])
	}
	executor.answers[decodeGid] = hostabi.LlmDecodeAnswer{LlmDecodeAnswerTokens: tokens}
}

func (executor *decodeExecutorScripted) LlmDecodeExecutorContextRemove(int64) {
	executor.removeCount++
}

func (executor *decodeExecutorScripted) LlmDecodeExecutorWaitEnd() {
	executor.waitEndOnce.Do(func() { close(executor.waitEnd) })
}
