package cxabihostllmserver

import (
	gidtag "github.com/skycoin/skycoin-cx/t0-cx-core-gidtag"
	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
)

// cxAbiLlmContext is one context, whose tokens the program writes into token_memory.
type cxAbiLlmContext struct {
	cxAbiLlmContextTokensGid  int64
	cxAbiLlmContextTokenCount int64
	cxAbiLlmContextGeneration uint32
	cxAbiLlmContextUsed       bool
}

func (host *CxAbiHostLlmServer) contextCreate(command cxabi.CxAbiCommandStructBytes, tokenMemory []byte) {
	tokenCount := command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructLlmContextCreateInputLlmContextTokenCountOffset)
	index := 0
	for index < len(host.cxAbiHostLlmServerContexts) && host.cxAbiHostLlmServerContexts[index].cxAbiLlmContextUsed {
		index++
	}
	if index == len(host.cxAbiHostLlmServerContexts) {
		command.CxAbiCommandStructErrorCodeWriteFon(cxabi.CxAbiCommandStructErrorCodeLlmTokenMemoryFull)
		return
	}
	tokensGid, tokenAddress, commandError := host.tokensCreate(tokenCount, tokenMemory)
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
	if commandError != cxabi.CxAbiCommandStructErrorCodeNone {
		return
	}
	row := &host.cxAbiHostLlmServerContexts[index]
	*row = cxAbiLlmContext{tokensGid, tokenCount, cxabi.CxAbiGidGenerationIncrementFof(row.cxAbiLlmContextGeneration), true}
	command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructLlmContextCreateOutputLlmContextGidOffset, cxabi.CxAbiGidMakeFof(gidtag.LlmContext, index, row.cxAbiLlmContextGeneration))
	command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructLlmContextCreateOutputLlmContextFirstTokenOffsetFromTokenMemoryStartOffset, tokenAddress)
}

// contextRemove frees the tokens of the context. A decode of it goes on, because it
// has a copy.
func (host *CxAbiHostLlmServer) contextRemove(command cxabi.CxAbiCommandStructBytes) {
	row := host.cxAbiLlmContextFindFof(command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructLlmContextRemoveInputLlmContextGidOffset))
	if row == nil {
		command.CxAbiCommandStructErrorCodeWriteFon(cxabi.CxAbiCommandStructErrorCodeLlmContextGidInvalid)
		return
	}
	row.cxAbiLlmContextUsed = false
	host.cxAbiHostLlmServerTokens.CxAbiBufferMngReferenceRemoveFon(row.cxAbiLlmContextTokensGid)
}

// cxAbiLlmContextFindFof returns the row of contextGid, nil for a gid of no context.
func (host *CxAbiHostLlmServer) cxAbiLlmContextFindFof(contextGid int64) *cxAbiLlmContext {
	index, generation, valid := cxabi.CxAbiGidIndexReadFof(contextGid, gidtag.LlmContext, len(host.cxAbiHostLlmServerContexts))
	if !valid || !host.cxAbiHostLlmServerContexts[index].cxAbiLlmContextUsed || host.cxAbiHostLlmServerContexts[index].cxAbiLlmContextGeneration != generation {
		return nil
	}
	return &host.cxAbiHostLlmServerContexts[index]
}

// tokensCreate takes tokenCount tokens of token_memory, all 0, and returns the index
// of the first one.
func (host *CxAbiHostLlmServer) tokensCreate(tokenCount int64, tokenMemory []byte) (tokensGid int64, tokenAddress int64, commandError cxabi.CxAbiCommandStructErrorCode) {
	switch {
	case tokenCount <= 0:
		return 0, 0, cxabi.CxAbiCommandStructErrorCodeInputOutOfRange
	case tokenCount > cxabi.CxAbiLlmTokenMemoryTokenCount:
		return 0, 0, cxabi.CxAbiCommandStructErrorCodeLlmTokenMemoryFull
	}
	tokensGid, addressBytes, commandError := host.cxAbiHostLlmServerTokens.CxAbiBufferMngBufferCreateFon(tokenCount*cxabi.CxAbiLlmTokenSizeBytes, tokenMemory)
	if commandError != cxabi.CxAbiCommandStructErrorCodeNone {
		return 0, 0, cxabi.CxAbiCommandStructErrorCodeLlmTokenMemoryFull
	}
	return tokensGid, addressBytes / cxabi.CxAbiLlmTokenSizeBytes, cxabi.CxAbiCommandStructErrorCodeNone
}
