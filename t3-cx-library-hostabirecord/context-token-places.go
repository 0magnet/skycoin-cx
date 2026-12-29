package hostabirecord

import (
	"encoding/binary"
	"hash/crc32"

	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
)

// contextTokenPlaces holds the place of each context, learned from context_create.
type contextTokenPlaces [hostabi.ContextCountMaximum]tokenPlace

// contextTokenPlaceLearn keeps the place a context_create gave.
func (places *contextTokenPlaces) contextTokenPlaceLearn(command hostabi.Command) {
	if command.CommandTypeOf() == hostabi.CommandTypeLlmContextContextCreate && command.CommandErrorOf() == hostabi.CommandErrorNone {
		index := uint32(command.CommandField(hostabi.LlmContextContextCreateContextGidOffset)) % hostabi.ContextCountMaximum
		places[index] = tokenPlace{command.CommandField(hostabi.LlmContextContextCreateTokenAddressOffset), command.CommandField(hostabi.LlmContextContextCreateTokenCountOffset)}
	}
}

// commandTokens returns the bytes of the tokens of command: the context of
// decode-queue_context-add and the answer of decode_tokens-read, else nil.
func (places *contextTokenPlaces) commandTokens(command hostabi.Command, tokenMemory []byte) []byte {
	switch command.CommandTypeOf() {
	case hostabi.CommandTypeLlmAsynchronousDecodeQueueContextAdd:
		index := uint32(command.CommandField(hostabi.LlmAsynchronousDecodeQueueContextAddContextGidOffset)) % hostabi.ContextCountMaximum
		return places[index].tokenPlaceBytes(tokenMemory)
	case hostabi.CommandTypeLlmAsynchronousDecodeTokensRead:
		answer := tokenPlace{command.CommandField(hostabi.LlmAsynchronousDecodeTokensReadTokenAddressOffset), command.CommandField(hostabi.LlmAsynchronousDecodeTokensReadTokenCountOffset)}
		return answer.tokenPlaceBytes(tokenMemory)
	}
	return nil
}

// commandTokensRecorded reports a command whose entry ends with the size of its
// tokens in bytes as u32 and the tokens.
func commandTokensRecorded(commandType hostabi.CommandType) bool {
	return commandType == hostabi.CommandTypeLlmAsynchronousDecodeQueueContextAdd || commandType == hostabi.CommandTypeLlmAsynchronousDecodeTokensRead
}

// commandTokensAppend appends the tokens of command, which ran, to buffer.
func (places *contextTokenPlaces) commandTokensAppend(buffer []byte, command hostabi.Command, tokenMemory []byte) []byte {
	if !commandTokensRecorded(command.CommandTypeOf()) {
		return buffer
	}
	var tokens []byte
	if command.CommandErrorOf() == hostabi.CommandErrorNone {
		tokens = places.commandTokens(command, tokenMemory)
	}
	return append(binary.LittleEndian.AppendUint32(buffer, uint32(len(tokens))), tokens...)
}

// commandTokensReplay gives the program the tokens of command, which holds its
// recorded outputs, and returns the entries after them.
func (places *contextTokenPlaces) commandTokensReplay(entries []byte, command hostabi.Command, tokenMemory []byte) []byte {
	if command.CommandTypeOf() == hostabi.CommandTypeLlmContextContextCreate && command.CommandErrorOf() == hostabi.CommandErrorNone {
		created := tokenPlace{command.CommandField(hostabi.LlmContextContextCreateTokenAddressOffset), command.CommandField(hostabi.LlmContextContextCreateTokenCountOffset)}
		clear(created.tokenPlaceBytes(tokenMemory))
	}
	if !commandTokensRecorded(command.CommandTypeOf()) {
		return entries
	}
	tokensEnd := recordTokensSizeBytes + int(binary.LittleEndian.Uint32(entries))
	if command.CommandTypeOf() == hostabi.CommandTypeLlmAsynchronousDecodeTokensRead {
		copy(places.commandTokens(command, tokenMemory), entries[recordTokensSizeBytes:tokensEnd])
	}
	return entries[tokensEnd:]
}

// recordTokensSizeBytes is the size of the u32 before the tokens of an entry.
const recordTokensSizeBytes = 4

// tokenChecksum adds the tokens of a context that a decode-queue_context-add names.
func (places *contextTokenPlaces) tokenChecksum(checksum uint32, command hostabi.Command, tokenMemory []byte) uint32 {
	if command.CommandTypeOf() != hostabi.CommandTypeLlmAsynchronousDecodeQueueContextAdd {
		return checksum
	}
	return crc32.Update(checksum, recordChecksumTable, places.commandTokens(command, tokenMemory))
}
