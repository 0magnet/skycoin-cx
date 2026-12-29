package cxabihostcommandoutputfile

import (
	"encoding/binary"
	"hash/crc32"

	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
)

// cxAbiLlmContextTokenPlaces holds the place of each context, learned from context_create.
type cxAbiLlmContextTokenPlaces [cxabi.CxAbiLlmContextCountMaximum]cxAbiLlmTokenPlace

// cxAbiLlmContextTokenPlaceLearn keeps the place a context_create gave.
func (places *cxAbiLlmContextTokenPlaces) cxAbiLlmContextTokenPlaceLearn(command cxabi.CxAbiCommandStructBytes) {
	if command.CxAbiCommandStructTypeCodeReadFof() == cxabi.CxAbiCommandStructTypeCodeLlmContextContextCreate && command.CxAbiCommandStructErrorCodeReadFof() == cxabi.CxAbiCommandStructErrorCodeNone {
		index := uint32(command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructLlmContextContextCreateContextGidOffset)) % cxabi.CxAbiLlmContextCountMaximum
		places[index] = cxAbiLlmTokenPlace{command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructLlmContextContextCreateTokenAddressOffset), command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructLlmContextContextCreateTokenCountOffset)}
	}
}

// commandTokens returns the bytes of the tokens of command: the context of
// decode-queue_context-add and the output of decode_tokens-read, else nil.
func (places *cxAbiLlmContextTokenPlaces) commandTokens(command cxabi.CxAbiCommandStructBytes, tokenMemory []byte) []byte {
	switch command.CxAbiCommandStructTypeCodeReadFof() {
	case cxabi.CxAbiCommandStructTypeCodeLlmAsynchronousDecodeQueueContextAdd:
		index := uint32(command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructLlmAsynchronousDecodeQueueContextAddContextGidOffset)) % cxabi.CxAbiLlmContextCountMaximum
		return places[index].cxAbiLlmTokenPlaceBytes(tokenMemory)
	case cxabi.CxAbiCommandStructTypeCodeLlmAsynchronousDecodeTokensRead:
		decodeOutput := cxAbiLlmTokenPlace{command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructLlmAsynchronousDecodeTokensReadTokenAddressOffset), command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructLlmAsynchronousDecodeTokensReadTokenCountOffset)}
		return decodeOutput.cxAbiLlmTokenPlaceBytes(tokenMemory)
	}
	return nil
}

// commandTokensWritten reports a command whose entry ends with the size of its
// tokens in bytes as u32 and the tokens.
func commandTokensWritten(commandType cxabi.CxAbiCommandStructTypeCode) bool {
	return commandType == cxabi.CxAbiCommandStructTypeCodeLlmAsynchronousDecodeQueueContextAdd || commandType == cxabi.CxAbiCommandStructTypeCodeLlmAsynchronousDecodeTokensRead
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
	if command.CxAbiCommandStructTypeCodeReadFof() == cxabi.CxAbiCommandStructTypeCodeLlmContextContextCreate && command.CxAbiCommandStructErrorCodeReadFof() == cxabi.CxAbiCommandStructErrorCodeNone {
		created := cxAbiLlmTokenPlace{command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructLlmContextContextCreateTokenAddressOffset), command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructLlmContextContextCreateTokenCountOffset)}
		clear(created.cxAbiLlmTokenPlaceBytes(tokenMemory))
	}
	if !commandTokensWritten(command.CxAbiCommandStructTypeCodeReadFof()) {
		return entries
	}
	tokensEnd := cxAbiHostCommandOutputFileTokensSizeBytes + int(binary.LittleEndian.Uint32(entries))
	if command.CxAbiCommandStructTypeCodeReadFof() == cxabi.CxAbiCommandStructTypeCodeLlmAsynchronousDecodeTokensRead {
		copy(places.commandTokens(command, tokenMemory), entries[cxAbiHostCommandOutputFileTokensSizeBytes:tokensEnd])
	}
	return entries[tokensEnd:]
}

// cxAbiHostCommandOutputFileTokensSizeBytes is the size of the u32 before the tokens of an entry.
const cxAbiHostCommandOutputFileTokensSizeBytes = 4

// tokenChecksum adds the tokens of a context that a decode-queue_context-add names.
func (places *cxAbiLlmContextTokenPlaces) tokenChecksum(checksum uint32, command cxabi.CxAbiCommandStructBytes, tokenMemory []byte) uint32 {
	if command.CxAbiCommandStructTypeCodeReadFof() != cxabi.CxAbiCommandStructTypeCodeLlmAsynchronousDecodeQueueContextAdd {
		return checksum
	}
	return crc32.Update(checksum, cxAbiHostCommandOutputFileChecksumTable, places.commandTokens(command, tokenMemory))
}
