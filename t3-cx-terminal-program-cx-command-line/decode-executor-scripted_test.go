package cx

import (
	"sync"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
)

// decodeExecutorScripted answers the decodes in the order of its script. Each wait
// brings one answer more, and a wait after the last one lasts until
// CxAbiLlmDecodeExecutorOutputWaitEndFon.
type decodeExecutorScripted struct {
	// decodeExecutorScriptedOrder holds numbers of decodes, 0 for the first added.
	decodeExecutorScriptedOrder []int
	// decodeExecutorScriptedError is the answer to a context that starts with 0.
	decodeExecutorScriptedError cxabi.CxAbiCommandStructErrorCode
	decodeExecutorScriptedGids  []int64
	answers                     map[int64]cxabi.CxAbiLlmDecodeOutput
	contexts                    map[int64][]int32
	waitCount                   int
	removeCount                 int
	// decodeExecutorScriptedLastWait closes when the wait without an answer starts.
	decodeExecutorScriptedLastWait     chan struct{}
	decodeExecutorScriptedLastWaitOnce sync.Once
	waitEnd                            chan struct{}
	waitEndOnce                        sync.Once
}

func decodeExecutorScriptedMake(order ...int) *decodeExecutorScripted {
	return &decodeExecutorScripted{decodeExecutorScriptedOrder: order, answers: map[int64]cxabi.CxAbiLlmDecodeOutput{}, contexts: map[int64][]int32{}, waitEnd: make(chan struct{}), decodeExecutorScriptedLastWait: make(chan struct{})}
}

func (executor *decodeExecutorScripted) CxAbiLlmDecodeExecutorDecodeStartFon(decodeGid int64, contextTokens []int32) {
	executor.decodeExecutorScriptedGids = append(executor.decodeExecutorScriptedGids, decodeGid)
	executor.contexts[decodeGid] = contextTokens
}

func (executor *decodeExecutorScripted) CxAbiLlmDecodeExecutorOutputReadFof(decodeGid int64) (cxabi.CxAbiLlmDecodeOutput, bool) {
	answer, answered := executor.answers[decodeGid]
	return answer, answered
}

// CxAbiLlmDecodeExecutorOutputWaitFof answers a context with its tokens backwards and their count.
func (executor *decodeExecutorScripted) CxAbiLlmDecodeExecutorOutputWaitFof(int64) {
	executor.waitCount++
	if len(executor.decodeExecutorScriptedOrder) == 0 {
		executor.decodeExecutorScriptedLastWaitOnce.Do(func() { close(executor.decodeExecutorScriptedLastWait) })
		<-executor.waitEnd
		return
	}
	decodeGid := executor.decodeExecutorScriptedGids[executor.decodeExecutorScriptedOrder[0]]
	executor.decodeExecutorScriptedOrder = executor.decodeExecutorScriptedOrder[1:]
	contextTokens := executor.contexts[decodeGid]
	if contextTokens[0] == 0 {
		executor.answers[decodeGid] = cxabi.CxAbiLlmDecodeOutput{CxAbiLlmDecodeOutputErrorCode: executor.decodeExecutorScriptedError}
		return
	}
	tokens := []int32{int32(len(contextTokens))}
	for index := range contextTokens {
		tokens = append(tokens, contextTokens[len(contextTokens)-1-index])
	}
	executor.answers[decodeGid] = cxabi.CxAbiLlmDecodeOutput{CxAbiLlmDecodeOutputTokens: tokens}
}

func (executor *decodeExecutorScripted) CxAbiLlmDecodeExecutorDecodeRemoveFon(int64) {
	executor.removeCount++
}

func (executor *decodeExecutorScripted) CxAbiLlmDecodeExecutorOutputWaitEndFon() {
	executor.waitEndOnce.Do(func() { close(executor.waitEnd) })
}
