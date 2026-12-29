package cx

import (
	"sync"

	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
)

// decodeExecutorScripted answers the decodes in the order of its script. Each wait
// brings one answer more, and a wait after the last one lasts until
// CxAbiLlmDecodeExecutorAnswerWaitEndFon.
type decodeExecutorScripted struct {
	// decodeExecutorScriptedOrder holds numbers of decodes, 0 for the first added.
	decodeExecutorScriptedOrder []int
	// decodeExecutorScriptedError is the answer to a context that starts with 0.
	decodeExecutorScriptedError cxabi.CxAbiCommandStructErrorCode
	decodeExecutorScriptedGids  []int64
	answers                     map[int64]cxabi.CxAbiLlmDecodeAnswer
	contexts                    map[int64][]int32
	waitCount                   int
	removeCount                 int
	waitEnd                     chan struct{}
	waitEndOnce                 sync.Once
}

func decodeExecutorScriptedMake(order ...int) *decodeExecutorScripted {
	return &decodeExecutorScripted{decodeExecutorScriptedOrder: order, answers: map[int64]cxabi.CxAbiLlmDecodeAnswer{}, contexts: map[int64][]int32{}, waitEnd: make(chan struct{})}
}

func (executor *decodeExecutorScripted) CxAbiLlmDecodeExecutorDecodeStartFon(decodeGid int64, contextTokens []int32) {
	executor.decodeExecutorScriptedGids = append(executor.decodeExecutorScriptedGids, decodeGid)
	executor.contexts[decodeGid] = contextTokens
}

func (executor *decodeExecutorScripted) CxAbiLlmDecodeExecutorAnswerReadFof(decodeGid int64) (cxabi.CxAbiLlmDecodeAnswer, bool) {
	answer, answered := executor.answers[decodeGid]
	return answer, answered
}

// CxAbiLlmDecodeExecutorAnswerWaitFof answers a context with its tokens backwards and their count.
func (executor *decodeExecutorScripted) CxAbiLlmDecodeExecutorAnswerWaitFof(int64) {
	executor.waitCount++
	if len(executor.decodeExecutorScriptedOrder) == 0 {
		<-executor.waitEnd
		return
	}
	decodeGid := executor.decodeExecutorScriptedGids[executor.decodeExecutorScriptedOrder[0]]
	executor.decodeExecutorScriptedOrder = executor.decodeExecutorScriptedOrder[1:]
	contextTokens := executor.contexts[decodeGid]
	if contextTokens[0] == 0 {
		executor.answers[decodeGid] = cxabi.CxAbiLlmDecodeAnswer{CxAbiLlmDecodeAnswerErrorCode: executor.decodeExecutorScriptedError}
		return
	}
	tokens := []int32{int32(len(contextTokens))}
	for index := range contextTokens {
		tokens = append(tokens, contextTokens[len(contextTokens)-1-index])
	}
	executor.answers[decodeGid] = cxabi.CxAbiLlmDecodeAnswer{CxAbiLlmDecodeAnswerTokens: tokens}
}

func (executor *decodeExecutorScripted) CxAbiLlmDecodeExecutorDecodeRemoveFon(int64) {
	executor.removeCount++
}

func (executor *decodeExecutorScripted) CxAbiLlmDecodeExecutorAnswerWaitEndFon() {
	executor.waitEndOnce.Do(func() { close(executor.waitEnd) })
}
