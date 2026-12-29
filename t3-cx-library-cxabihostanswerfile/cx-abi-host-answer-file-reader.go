package cxabihostanswerfile

import (
	"bytes"
	"encoding/binary"
	"fmt"

	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
)

// CxAbiHostAnswerFileReader answers a run from the record of an earlier one. It opens no file.
// A command that differs from the record ends the program.
type CxAbiHostAnswerFileReader struct {
	cxAbiHostAnswerFileReaderInnerHost    cxabi.CxAbiHost
	cxAbiHostAnswerFileReaderEntries      []byte
	cxAbiHostAnswerFileReaderAddresses    bufferAddresses
	cxAbiHostAnswerFileReaderContexts     cxAbiLlmContextTokenPlaces
	cxAbiHostAnswerFileReaderCommandCount int64
	cxAbiHostAnswerFileReaderError        error
}

// CxAbiHostAnswerFileReaderMakeFof returns a host that answers from record. inner runs the
// commands that reach nothing outside the program, to compare them.
func CxAbiHostAnswerFileReaderMakeFof(inner cxabi.CxAbiHost, record []byte) (*CxAbiHostAnswerFileReader, error) {
	entries, found := bytes.CutPrefix(record, []byte(recordHeader))
	if !found {
		return nil, cxAbiHostAnswerFileError("it is not a host ABI record of this version")
	}
	if err := cxAbiHostAnswerFileEntriesCheck(entries); err != nil {
		return nil, err
	}
	return &CxAbiHostAnswerFileReader{cxAbiHostAnswerFileReaderInnerHost: inner, cxAbiHostAnswerFileReaderEntries: entries}, nil
}

// CxAbiHostCommandStructAnswerFon answers command, false when it differs from the record.
func (host *CxAbiHostAnswerFileReader) CxAbiHostCommandStructAnswerFon(command cxabi.CxAbiCommandStructBytes, bufferMemory []byte) bool {
	if host.cxAbiHostAnswerFileReaderError == nil {
		host.cxAbiHostAnswerFileReaderError = host.cxAbiHostAnswerFileReaderCommandAnswer(command, bufferMemory)
	}
	return host.cxAbiHostAnswerFileReaderError == nil
}

func (host *CxAbiHostAnswerFileReader) cxAbiHostAnswerFileReaderCommandAnswer(command cxabi.CxAbiCommandStructBytes, bufferMemory []byte) error {
	host.cxAbiHostAnswerFileReaderCommandCount++
	commandType := command.CxAbiCommandStructTypeCodeReadFof()
	entry := host.cxAbiHostAnswerFileReaderEntries
	recordedType := cxabi.CxAbiCommandStructTypeCode(binary.LittleEndian.Uint16(entry))
	if recordedType != commandType {
		return cxAbiHostAnswerFileError(fmt.Sprintf("command %d is %s, the record has %s", host.cxAbiHostAnswerFileReaderCommandCount, commandNameOf(commandType), commandNameOf(recordedType)))
	}
	inputs := host.cxAbiHostAnswerFileReaderContexts.tokenChecksum(host.cxAbiHostAnswerFileReaderAddresses.inputChecksum(command, bufferMemory), command, bufferMemory)
	if inputs != binary.LittleEndian.Uint32(entry[2:]) {
		return cxAbiHostAnswerFileError(fmt.Sprintf("command %d, %s, has other inputs than the record", host.cxAbiHostAnswerFileReaderCommandCount, commandNameOf(commandType)))
	}
	outputs := commandOutputs(command)
	recordedOutputs := entry[cxAbiHostAnswerFileEntryHeaderSizeBytes : cxAbiHostAnswerFileEntryHeaderSizeBytes+len(outputs)]
	recordedError := cxabi.CxAbiCommandStructErrorCode(binary.LittleEndian.Uint64(entry[10:]))
	host.cxAbiHostAnswerFileReaderEntries = entry[cxAbiHostAnswerFileEntryHeaderSizeBytes+len(outputs):]
	if commandComputed(commandType) {
		if !host.cxAbiHostAnswerFileReaderInnerHost.CxAbiHostCommandStructAnswerFon(command, bufferMemory) {
			return cxAbiHostAnswerFileError(fmt.Sprintf("command %d, %s, did not run", host.cxAbiHostAnswerFileReaderCommandCount, commandNameOf(commandType)))
		}
		if command.CxAbiCommandStructErrorCodeReadFof() != recordedError || !bytes.Equal(outputs, recordedOutputs) || outputChecksum(command) != binary.LittleEndian.Uint32(entry[6:]) {
			return cxAbiHostAnswerFileError(fmt.Sprintf("command %d, %s, gives another result than the record", host.cxAbiHostAnswerFileReaderCommandCount, commandNameOf(commandType)))
		}
		host.cxAbiHostAnswerFileReaderAddresses.bufferAddressLearn(command)
		return nil
	}
	copy(outputs, recordedOutputs)
	command.CxAbiCommandStructErrorCodeWriteFon(recordedError)
	host.cxAbiHostAnswerFileReaderContexts.cxAbiLlmContextTokenPlaceLearn(command)
	host.cxAbiHostAnswerFileReaderEntries = host.cxAbiHostAnswerFileReaderContexts.commandTokensReplay(host.cxAbiHostAnswerFileReaderEntries, command, bufferMemory)
	if commandType == cxabi.CxAbiCommandStructTypeCodeFileBytesRead {
		byteCount := command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructFileBytesReadByteCountReadOffset)
		copy(host.cxAbiHostAnswerFileReaderAddresses.fileBytes(command, byteCount, bufferMemory), host.cxAbiHostAnswerFileReaderEntries[:byteCount])
		host.cxAbiHostAnswerFileReaderEntries = host.cxAbiHostAnswerFileReaderEntries[byteCount:]
	}
	return nil
}

// CxAbiHostAnswerFileReaderDifferenceReadFof returns how the run differed from the record, nil when it made
// every command of it.
func (host *CxAbiHostAnswerFileReader) CxAbiHostAnswerFileReaderDifferenceReadFof() error {
	if host.cxAbiHostAnswerFileReaderError == nil && binary.LittleEndian.Uint16(host.cxAbiHostAnswerFileReaderEntries) != cxAbiHostAnswerFileEntryEnd {
		return cxAbiHostAnswerFileError(fmt.Sprintf("the program ended after %d commands, before the record", host.cxAbiHostAnswerFileReaderCommandCount))
	}
	return host.cxAbiHostAnswerFileReaderError
}

// commandNameOf returns the name of commandType for a message.
func commandNameOf(commandType cxabi.CxAbiCommandStructTypeCode) cxabi.CxAbiCommandStructNameText {
	if commandType == cxAbiHostAnswerFileEntryEnd {
		return "its end"
	}
	return cxabi.CxAbiCommandStructDefinitionFindFof(commandType).CxAbiCommandStructDefinitionNameText
}
