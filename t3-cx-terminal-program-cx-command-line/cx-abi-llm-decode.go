package cx

import (
	"encoding/binary"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
)

// cxAbiLlmDecode is one decode that the program added and did not remove.
type cxAbiLlmDecode struct {
	cxAbiLlmDecodeOutput cxabi.CxAbiLlmDecodeOutput
	// cxAbiLlmDecodeTokensGid is 0 until llm-decode_read-decoded-tokens gave the output a place.
	cxAbiLlmDecodeTokensGid     int64
	cxAbiLlmDecodeTokenAddress  int64
	cxAbiLlmDecodeGeneration    uint32
	cxAbiLlmDecodeUsed          bool
	cxAbiLlmDecodeOutputWritten bool
}

// decodeQueueContextAdd gives the executor a copy of the context, so later writes of
// the program do not reach the decode.
func (host *cxAbiHostLlmServer) decodeQueueContextAdd(command cxabi.CxAbiCommandStructBytes, tokenMemory []byte) {
	context := host.cxAbiLlmContextFindFof(command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructLlmDecodeQueueAddLlmContextInputLlmContextGidOffset))
	if context == nil {
		command.CxAbiCommandStructErrorCodeWriteFon(cxabi.CxAbiCommandStructErrorCodeLlmContextGidInvalid)
		return
	}
	if host.cxAbiHostLlmServerDecodeExecutor == nil {
		command.CxAbiCommandStructErrorCodeWriteFon(cxabi.CxAbiCommandStructErrorCodeCommandUnsupported)
		return
	}
	index := 0
	for index < len(host.cxAbiHostLlmServerDecodes) && host.cxAbiHostLlmServerDecodes[index].cxAbiLlmDecodeUsed {
		index++
	}
	if index == len(host.cxAbiHostLlmServerDecodes) {
		command.CxAbiCommandStructErrorCodeWriteFon(cxabi.CxAbiCommandStructErrorCodeLlmDecodeCountFull)
		return
	}
	content, commandError := host.cxAbiHostLlmServerTokens.CxAbiBufferMngBufferBytesFindFof(context.cxAbiLlmContextTokensGid, 0, context.cxAbiLlmContextTokenCount*cxabi.CxAbiLlmTokenSizeBytes, tokenMemory)
	if commandError != cxabi.CxAbiCommandStructErrorCodeNone {
		command.CxAbiCommandStructErrorCodeWriteFon(commandError)
		return
	}
	contextTokens := make([]int32, context.cxAbiLlmContextTokenCount)
	for tokenIndex := range contextTokens {
		contextTokens[tokenIndex] = int32(binary.LittleEndian.Uint32(content[tokenIndex*cxabi.CxAbiLlmTokenSizeBytes:]))
	}
	row := &host.cxAbiHostLlmServerDecodes[index]
	*row = cxAbiLlmDecode{cxAbiLlmDecodeGeneration: row.cxAbiLlmDecodeGeneration%cxAbiLlmDecodeGidGenerationLast + cxAbiLlmDecodeGidGenerationFirst, cxAbiLlmDecodeUsed: true}
	decodeGid := int64(cxAbiLlmDecodeGidMake(row.cxAbiLlmDecodeGeneration, uint32(index)))
	command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructLlmDecodeQueueAddLlmContextOutputLlmDecodeGidOffset, decodeGid)
	host.cxAbiHostLlmServerDecodeExecutor.CxAbiLlmDecodeExecutorDecodeStartFon(decodeGid, contextTokens)
}

// decodeTokensRead gives the output its place in token_memory at the first read, so
// the order in which outputs arrive does not change an address.
func (host *cxAbiHostLlmServer) decodeTokensRead(command cxabi.CxAbiCommandStructBytes, tokenMemory []byte) {
	decodeGid := command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructLlmDecodeReadDecodedTokensInputLlmDecodeGidOffset)
	row := host.cxAbiLlmDecodeFindFof(decodeGid)
	if row == nil || !host.decodeOutputTake(decodeGid, row) {
		command.CxAbiCommandStructErrorCodeWriteFon(cxabi.CxAbiCommandStructErrorCodeLlmDecodeGidInvalid)
		return
	}
	command.CxAbiCommandStructErrorCodeWriteFon(row.cxAbiLlmDecodeOutput.CxAbiLlmDecodeOutputErrorCode)
	tokens := row.cxAbiLlmDecodeOutput.CxAbiLlmDecodeOutputTokens
	if row.cxAbiLlmDecodeOutput.CxAbiLlmDecodeOutputErrorCode != cxabi.CxAbiCommandStructErrorCodeNone || len(tokens) == 0 {
		return
	}
	if row.cxAbiLlmDecodeTokensGid == 0 {
		var commandError cxabi.CxAbiCommandStructErrorCode
		row.cxAbiLlmDecodeTokensGid, row.cxAbiLlmDecodeTokenAddress, commandError = host.tokensCreate(int64(len(tokens)), tokenMemory)
		if commandError != cxabi.CxAbiCommandStructErrorCodeNone {
			command.CxAbiCommandStructErrorCodeWriteFon(commandError)
			return
		}
	}
	for tokenIndex, token := range tokens {
		binary.LittleEndian.PutUint32(tokenMemory[(row.cxAbiLlmDecodeTokenAddress+int64(tokenIndex))*cxabi.CxAbiLlmTokenSizeBytes:], uint32(token))
	}
	command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructLlmDecodeReadDecodedTokensOutputLlmDecodedTokenCountOffset, int64(len(tokens)))
	command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructLlmDecodeReadDecodedTokensOutputLlmDecodedFirstTokenOffsetFromTokenMemoryStartOffset, row.cxAbiLlmDecodeTokenAddress)
}

func (host *cxAbiHostLlmServer) decodeQueueContextRemove(command cxabi.CxAbiCommandStructBytes) {
	decodeGid := command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructLlmDecodeQueueRemoveLlmDecodeInputLlmDecodeGidOffset)
	row := host.cxAbiLlmDecodeFindFof(decodeGid)
	if row == nil {
		command.CxAbiCommandStructErrorCodeWriteFon(cxabi.CxAbiCommandStructErrorCodeLlmDecodeGidInvalid)
		return
	}
	if row.cxAbiLlmDecodeTokensGid != 0 {
		host.cxAbiHostLlmServerTokens.CxAbiBufferMngReferenceRemoveFon(row.cxAbiLlmDecodeTokensGid)
	}
	*row = cxAbiLlmDecode{cxAbiLlmDecodeGeneration: row.cxAbiLlmDecodeGeneration}
	host.cxAbiHostLlmServerDecodeExecutor.CxAbiLlmDecodeExecutorDecodeRemoveFon(decodeGid)
}

// cxAbiLlmDecodeFindFof returns the row of decodeGid, nil for a gid of no decode or of a
// removed one.
func (host *cxAbiHostLlmServer) cxAbiLlmDecodeFindFof(decodeGid int64) *cxAbiLlmDecode {
	index := cxAbiLlmDecodeGidReadIndex(cxAbiLlmDecodeGid(decodeGid))
	if uint64(index) >= uint64(len(host.cxAbiHostLlmServerDecodes)) {
		return nil
	}
	row := &host.cxAbiHostLlmServerDecodes[index]
	if !row.cxAbiLlmDecodeUsed || cxAbiLlmDecodeGid(decodeGid) != cxAbiLlmDecodeGidMake(row.cxAbiLlmDecodeGeneration, index) {
		return nil
	}
	return row
}

// decodeOutputTake keeps the output of row once there is one. False means that the
// program has to wait.
func (host *cxAbiHostLlmServer) decodeOutputTake(decodeGid int64, row *cxAbiLlmDecode) bool {
	if !row.cxAbiLlmDecodeOutputWritten {
		row.cxAbiLlmDecodeOutput, row.cxAbiLlmDecodeOutputWritten = host.cxAbiHostLlmServerDecodeExecutor.CxAbiLlmDecodeExecutorOutputReadFof(decodeGid)
	}
	return row.cxAbiLlmDecodeOutputWritten
}
