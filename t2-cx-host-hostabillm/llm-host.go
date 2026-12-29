// Package hostabillm answers the commands of the host ABIs of the LLM,
// docs/CxHostAbiLlm.md. A hostabi.LlmDecodeExecutor of the embedder runs the decodes.
package hostabillm

import hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"

// LlmHost runs the commands of the LLM for one program and gives every other
// command to its inner host.
type LlmHost struct {
	llmHostInner          hostabi.CommandHost
	llmHostInnerWait      hostabi.CommandWaitHost
	llmHostDecodeExecutor hostabi.LlmDecodeExecutor
	llmHostContexts       [hostabi.ContextCountMaximum]contextRow
	llmHostDecodes        [hostabi.DecodeQueueCountMaximum]decodeRow
	// llmHostTokens divides token_memory. Its gids stay inside of this host.
	llmHostTokens hostabi.BufferTable
}

// LlmHostMake returns a host around inner. Without a decodeExecutor every
// decode-queue_context-add gives CommandErrorUnsupported.
func LlmHostMake(inner hostabi.CommandHost, decodeExecutor hostabi.LlmDecodeExecutor) *LlmHost {
	innerWait, _ := inner.(hostabi.CommandWaitHost)
	return &LlmHost{llmHostInner: inner, llmHostInnerWait: innerWait, llmHostDecodeExecutor: decodeExecutor}
}

// CommandHostRun runs command. For a command of the LLM memory is token_memory.
func (host *LlmHost) CommandHostRun(command hostabi.Command, memory []byte) bool {
	switch command.CommandTypeOf() {
	case hostabi.CommandTypeLlmContextContextCreate:
		host.contextCreate(command, memory)
	case hostabi.CommandTypeLlmContextContextRemove:
		host.contextRemove(command)
	case hostabi.CommandTypeLlmAsynchronousDecodeQueueContextAdd:
		host.decodeQueueContextAdd(command, memory)
	case hostabi.CommandTypeLlmAsynchronousDecodeTokensRead:
		host.decodeTokensRead(command, memory)
	case hostabi.CommandTypeLlmAsynchronousDecodeQueueContextRemove:
		host.decodeQueueContextRemove(command)
	default:
		return host.llmHostInner.CommandHostRun(command, memory)
	}
	return true
}
