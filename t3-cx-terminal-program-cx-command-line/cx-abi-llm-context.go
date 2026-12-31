package cx

import (
	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
)

// cxAbiLlmContext is one context, whose tokens the program writes into token_memory.
type cxAbiLlmContext struct {
	cxAbiLlmContextTokensGid  int64
	cxAbiLlmContextTokenCount int64
	cxAbiLlmContextGeneration uint32
	cxAbiLlmContextUsed       bool
}

func (host *cxAbiHostLlmServer) contextCreate(command cxabi.CxAbiCommandStructBytes, tokenMemory []byte) {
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
	*row = cxAbiLlmContext{tokensGid, tokenCount, row.cxAbiLlmContextGeneration%cxAbiLlmContextGidGenerationLast + cxAbiLlmContextGidGenerationFirst, true}
	command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructLlmContextCreateOutputLlmContextGidOffset, int64(cxAbiLlmContextGidMake(row.cxAbiLlmContextGeneration, uint32(index))))
	command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructLlmContextCreateOutputLlmContextFirstTokenOffsetFromTokenMemoryStartOffset, tokenAddress)
}

// contextRemove frees the tokens of the context. A decode of it goes on, because it
// has a copy.
func (host *cxAbiHostLlmServer) contextRemove(command cxabi.CxAbiCommandStructBytes) {
	row := host.cxAbiLlmContextFindFof(command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructLlmContextRemoveInputLlmContextGidOffset))
	if row == nil {
		command.CxAbiCommandStructErrorCodeWriteFon(cxabi.CxAbiCommandStructErrorCodeLlmContextGidInvalid)
		return
	}
	row.cxAbiLlmContextUsed = false
	host.cxAbiHostLlmServerTokens.CxAbiBufferMngReferenceRemoveFon(row.cxAbiLlmContextTokensGid)
}

// cxAbiLlmContextFindFof returns the row of contextGid, nil for a gid of no context.
func (host *cxAbiHostLlmServer) cxAbiLlmContextFindFof(contextGid int64) *cxAbiLlmContext {
	index := cxAbiLlmContextGidReadIndex(cxAbiLlmContextGid(contextGid))
	if uint64(index) >= uint64(len(host.cxAbiHostLlmServerContexts)) {
		return nil
	}
	row := &host.cxAbiHostLlmServerContexts[index]
	if !row.cxAbiLlmContextUsed || cxAbiLlmContextGid(contextGid) != cxAbiLlmContextGidMake(row.cxAbiLlmContextGeneration, index) {
		return nil
	}
	return row
}

// tokensCreate takes tokenCount tokens of token_memory, all 0, and returns the index
// of the first one.
func (host *cxAbiHostLlmServer) tokensCreate(tokenCount int64, tokenMemory []byte) (tokensGid int64, tokenAddress int64, commandError cxabi.CxAbiCommandStructErrorCode) {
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
