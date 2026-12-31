package cxabihostcommandoutputfile

import (
	"encoding/binary"
	"hash/crc32"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
)

// cxAbiLlmContextTokenPlaces holds the place of each context, learned from llm-context_create.
type cxAbiLlmContextTokenPlaces [cxabi.CxAbiLlmContextCountMaximum]cxAbiLlmTokenPlace

// cxAbiLlmContextTokenPlaceLearn keeps the place a llm-context_create gave.
func (places *cxAbiLlmContextTokenPlaces) cxAbiLlmContextTokenPlaceLearn(command cxabi.CxAbiCommandStructBytes) {
	if command.CxAbiCommandStructTypeCodeReadFof() == cxabi.CxAbiCommandStructTypeCodeLlmContextCreate && command.CxAbiCommandStructErrorCodeReadFof() == cxabi.CxAbiCommandStructErrorCodeNone {
		index := uint32(command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructLlmContextCreateOutputLlmContextGidOffset)) % cxabi.CxAbiLlmContextCountMaximum
		places[index] = cxAbiLlmTokenPlace{command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructLlmContextCreateOutputLlmContextFirstTokenOffsetFromTokenMemoryStartOffset), command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructLlmContextCreateInputLlmContextTokenCountOffset)}
	}
}

// commandTokens returns the bytes of the tokens of command: the context of
// llm-decode-queue_add-llm-context and the output of llm-decode_read-decoded-tokens, else nil.
func (places *cxAbiLlmContextTokenPlaces) commandTokens(command cxabi.CxAbiCommandStructBytes, tokenMemory []byte) []byte {
	switch command.CxAbiCommandStructTypeCodeReadFof() {
	case cxabi.CxAbiCommandStructTypeCodeLlmDecodeQueueAddLlmContext:
		index := uint32(command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructLlmDecodeQueueAddLlmContextInputLlmContextGidOffset)) % cxabi.CxAbiLlmContextCountMaximum
		return places[index].cxAbiLlmTokenPlaceBytes(tokenMemory)
	case cxabi.CxAbiCommandStructTypeCodeLlmDecodeReadDecodedTokens:
		decodeOutput := cxAbiLlmTokenPlace{command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructLlmDecodeReadDecodedTokensOutputLlmDecodedFirstTokenOffsetFromTokenMemoryStartOffset), command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructLlmDecodeReadDecodedTokensOutputLlmDecodedTokenCountOffset)}
		return decodeOutput.cxAbiLlmTokenPlaceBytes(tokenMemory)
	}
	return nil
}

// commandTokensWritten reports a command whose entry ends with the size of its
// tokens in bytes as u32 and the tokens.
func commandTokensWritten(commandType cxabi.CxAbiCommandStructTypeCode) bool {
	return commandType == cxabi.CxAbiCommandStructTypeCodeLlmDecodeQueueAddLlmContext || commandType == cxabi.CxAbiCommandStructTypeCodeLlmDecodeReadDecodedTokens
}

// commandTokensAppend appends the tokens of command, which ran, to buffer.
func (places *cxAbiLlmContextTokenPlaces) commandTokensAppend(buffer []byte, command cxabi.CxAbiCommandStructBytes, tokenMemory []byte) []byte {
	if !commandTokensWritten(command.CxAbiCommandStructTypeCodeReadFof()) {
		return buffer
	}
	var tokens []byte
	if command.CxAbiCommandStructErrorCodeReadFof() == cxabi.CxAbiCommandStructErrorCodeNone {
		tokens = places.commandTokens(command, tokenMemory)
	}
	return append(binary.LittleEndian.AppendUint32(buffer, uint32(len(tokens))), tokens...)
}

// commandTokensReplay gives the program the tokens of command, which holds its
// outputs in the file, and returns the entries after them.
func (places *cxAbiLlmContextTokenPlaces) commandTokensReplay(entries []byte, command cxabi.CxAbiCommandStructBytes, tokenMemory []byte) []byte {
	if command.CxAbiCommandStructTypeCodeReadFof() == cxabi.CxAbiCommandStructTypeCodeLlmContextCreate && command.CxAbiCommandStructErrorCodeReadFof() == cxabi.CxAbiCommandStructErrorCodeNone {
		created := cxAbiLlmTokenPlace{command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructLlmContextCreateOutputLlmContextFirstTokenOffsetFromTokenMemoryStartOffset), command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructLlmContextCreateInputLlmContextTokenCountOffset)}
		clear(created.cxAbiLlmTokenPlaceBytes(tokenMemory))
	}
	if !commandTokensWritten(command.CxAbiCommandStructTypeCodeReadFof()) {
		return entries
	}
	tokensEnd := cxAbiHostCommandOutputFileTokensSizeBytes + int(binary.LittleEndian.Uint32(entries))
	if command.CxAbiCommandStructTypeCodeReadFof() == cxabi.CxAbiCommandStructTypeCodeLlmDecodeReadDecodedTokens {
		copy(places.commandTokens(command, tokenMemory), entries[cxAbiHostCommandOutputFileTokensSizeBytes:tokensEnd])
	}
	return entries[tokensEnd:]
}

// cxAbiHostCommandOutputFileTokensSizeBytes is the size of the u32 before the tokens of an entry.
const cxAbiHostCommandOutputFileTokensSizeBytes = 4

// tokenChecksum adds the tokens of a context that a llm-decode-queue_add-llm-context names.
func (places *cxAbiLlmContextTokenPlaces) tokenChecksum(checksum uint32, command cxabi.CxAbiCommandStructBytes, tokenMemory []byte) uint32 {
	if command.CxAbiCommandStructTypeCodeReadFof() != cxabi.CxAbiCommandStructTypeCodeLlmDecodeQueueAddLlmContext {
		return checksum
	}
	return crc32.Update(checksum, cxAbiHostCommandOutputFileChecksumTable, places.commandTokens(command, tokenMemory))
}
