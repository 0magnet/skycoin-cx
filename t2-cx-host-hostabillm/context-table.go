package hostabillm

import (
	gidtag "github.com/skycoin/skycoin-cx/t0-cx-core-gidtag"
	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
)

// contextRow is one context, whose tokens the program writes into token_memory.
type contextRow struct {
	contextRowTokensGid  int64
	contextRowTokenCount int64
	contextRowGeneration uint32
	contextRowUsed       bool
}

func (host *LlmHost) contextCreate(command hostabi.Command, tokenMemory []byte) {
	tokenCount := command.CommandField(hostabi.LlmContextContextCreateTokenCountOffset)
	index := 0
	for index < len(host.llmHostContexts) && host.llmHostContexts[index].contextRowUsed {
		index++
	}
	if index == len(host.llmHostContexts) {
		command.CommandErrorSet(hostabi.CommandErrorTokenMemoryFull)
		return
	}
	tokensGid, tokenAddress, commandError := host.tokensCreate(tokenCount, tokenMemory)
	command.CommandErrorSet(commandError)
	if commandError != hostabi.CommandErrorNone {
		return
	}
	row := &host.llmHostContexts[index]
	*row = contextRow{tokensGid, tokenCount, hostabi.ResourceGidGenerationNext(row.contextRowGeneration), true}
	command.CommandFieldSet(hostabi.LlmContextContextCreateContextGidOffset, hostabi.ResourceGidMake(gidtag.LlmContext, index, row.contextRowGeneration))
	command.CommandFieldSet(hostabi.LlmContextContextCreateTokenAddressOffset, tokenAddress)
}

// contextRemove frees the tokens of the context. A decode of it goes on, because it
// has a copy.
func (host *LlmHost) contextRemove(command hostabi.Command) {
	row := host.contextRowOf(command.CommandField(hostabi.LlmContextContextRemoveContextGidOffset))
	if row == nil {
		command.CommandErrorSet(hostabi.CommandErrorContextInvalid)
		return
	}
	row.contextRowUsed = false
	host.llmHostTokens.BufferTableReferenceRemove(row.contextRowTokensGid)
}

// contextRowOf returns the row of contextGid, nil for a gid of no context.
func (host *LlmHost) contextRowOf(contextGid int64) *contextRow {
	index, generation, valid := hostabi.ResourceGidIndex(contextGid, gidtag.LlmContext, len(host.llmHostContexts))
	if !valid || !host.llmHostContexts[index].contextRowUsed || host.llmHostContexts[index].contextRowGeneration != generation {
		return nil
	}
	return &host.llmHostContexts[index]
}

// tokensCreate takes tokenCount tokens of token_memory, all 0, and returns the index
// of the first one.
func (host *LlmHost) tokensCreate(tokenCount int64, tokenMemory []byte) (tokensGid int64, tokenAddress int64, commandError hostabi.CommandError) {
	switch {
	case tokenCount <= 0:
		return 0, 0, hostabi.CommandErrorRange
	case tokenCount > hostabi.TokenMemoryCount:
		return 0, 0, hostabi.CommandErrorTokenMemoryFull
	}
	tokensGid, addressBytes, commandError := host.llmHostTokens.BufferTableCreate(tokenCount*hostabi.TokenSizeBytes, tokenMemory)
	if commandError != hostabi.CommandErrorNone {
		return 0, 0, hostabi.CommandErrorTokenMemoryFull
	}
	return tokensGid, addressBytes / hostabi.TokenSizeBytes, hostabi.CommandErrorNone
}
