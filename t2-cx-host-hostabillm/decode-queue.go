package hostabillm

import (
	"encoding/binary"

	gidtag "github.com/skycoin/skycoin-cx/t0-cx-core-gidtag"
	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
)

// decodeRow is one decode that the program added and did not remove.
type decodeRow struct {
	decodeRowAnswer hostabi.LlmDecodeAnswer
	// decodeRowTokensGid is 0 until decode_tokens-read gave the answer a place.
	decodeRowTokensGid    int64
	decodeRowTokenAddress int64
	decodeRowGeneration   uint32
	decodeRowUsed         bool
	decodeRowAnswered     bool
}

// decodeQueueContextAdd gives the executor a copy of the context, so later writes of
// the program do not reach the decode.
func (host *LlmHost) decodeQueueContextAdd(command hostabi.Command, tokenMemory []byte) {
	context := host.contextRowOf(command.CommandField(hostabi.LlmAsynchronousDecodeQueueContextAddContextGidOffset))
	if context == nil {
		command.CommandErrorSet(hostabi.CommandErrorContextInvalid)
		return
	}
	if host.llmHostDecodeExecutor == nil {
		command.CommandErrorSet(hostabi.CommandErrorUnsupported)
		return
	}
	index := 0
	for index < len(host.llmHostDecodes) && host.llmHostDecodes[index].decodeRowUsed {
		index++
	}
	if index == len(host.llmHostDecodes) {
		command.CommandErrorSet(hostabi.CommandErrorDecodeQueueFull)
		return
	}
	content, commandError := host.llmHostTokens.BufferTableRange(context.contextRowTokensGid, 0, context.contextRowTokenCount*hostabi.TokenSizeBytes, tokenMemory)
	if commandError != hostabi.CommandErrorNone {
		command.CommandErrorSet(commandError)
		return
	}
	contextTokens := make([]int32, context.contextRowTokenCount)
	for tokenIndex := range contextTokens {
		contextTokens[tokenIndex] = int32(binary.LittleEndian.Uint32(content[tokenIndex*hostabi.TokenSizeBytes:]))
	}
	row := &host.llmHostDecodes[index]
	*row = decodeRow{decodeRowGeneration: hostabi.ResourceGidGenerationNext(row.decodeRowGeneration), decodeRowUsed: true}
	decodeGid := hostabi.ResourceGidMake(gidtag.LlmDecode, index, row.decodeRowGeneration)
	command.CommandFieldSet(hostabi.LlmAsynchronousDecodeQueueContextAddDecodeGidOffset, decodeGid)
	host.llmHostDecodeExecutor.LlmDecodeExecutorContextAdd(decodeGid, contextTokens)
}

// decodeTokensRead gives the answer its place in token_memory at the first read, so
// the order in which answers arrive does not change an address.
func (host *LlmHost) decodeTokensRead(command hostabi.Command, tokenMemory []byte) {
	decodeGid := command.CommandField(hostabi.LlmAsynchronousDecodeTokensReadDecodeGidOffset)
	row := host.decodeRowOf(decodeGid)
	if row == nil || !host.decodeAnswerTake(decodeGid, row) {
		command.CommandErrorSet(hostabi.CommandErrorDecodeInvalid)
		return
	}
	command.CommandErrorSet(row.decodeRowAnswer.LlmDecodeAnswerError)
	tokens := row.decodeRowAnswer.LlmDecodeAnswerTokens
	if row.decodeRowAnswer.LlmDecodeAnswerError != hostabi.CommandErrorNone || len(tokens) == 0 {
		return
	}
	if row.decodeRowTokensGid == 0 {
		var commandError hostabi.CommandError
		row.decodeRowTokensGid, row.decodeRowTokenAddress, commandError = host.tokensCreate(int64(len(tokens)), tokenMemory)
		if commandError != hostabi.CommandErrorNone {
			command.CommandErrorSet(commandError)
			return
		}
	}
	for tokenIndex, token := range tokens {
		binary.LittleEndian.PutUint32(tokenMemory[(row.decodeRowTokenAddress+int64(tokenIndex))*hostabi.TokenSizeBytes:], uint32(token))
	}
	command.CommandFieldSet(hostabi.LlmAsynchronousDecodeTokensReadTokenCountOffset, int64(len(tokens)))
	command.CommandFieldSet(hostabi.LlmAsynchronousDecodeTokensReadTokenAddressOffset, row.decodeRowTokenAddress)
}

func (host *LlmHost) decodeQueueContextRemove(command hostabi.Command) {
	decodeGid := command.CommandField(hostabi.LlmAsynchronousDecodeQueueContextRemoveDecodeGidOffset)
	row := host.decodeRowOf(decodeGid)
	if row == nil {
		command.CommandErrorSet(hostabi.CommandErrorDecodeInvalid)
		return
	}
	if row.decodeRowTokensGid != 0 {
		host.llmHostTokens.BufferTableReferenceRemove(row.decodeRowTokensGid)
	}
	*row = decodeRow{decodeRowGeneration: row.decodeRowGeneration}
	host.llmHostDecodeExecutor.LlmDecodeExecutorContextRemove(decodeGid)
}

// decodeRowOf returns the row of decodeGid, nil for a gid of no decode or of a
// removed one.
func (host *LlmHost) decodeRowOf(decodeGid int64) *decodeRow {
	index, generation, valid := hostabi.ResourceGidIndex(decodeGid, gidtag.LlmDecode, len(host.llmHostDecodes))
	if !valid || !host.llmHostDecodes[index].decodeRowUsed || host.llmHostDecodes[index].decodeRowGeneration != generation {
		return nil
	}
	return &host.llmHostDecodes[index]
}

// decodeAnswerTake keeps the answer of row once there is one. False means that the
// program has to wait.
func (host *LlmHost) decodeAnswerTake(decodeGid int64, row *decodeRow) bool {
	if !row.decodeRowAnswered {
		row.decodeRowAnswer, row.decodeRowAnswered = host.llmHostDecodeExecutor.LlmDecodeExecutorAnswerRead(decodeGid)
	}
	return row.decodeRowAnswered
}
