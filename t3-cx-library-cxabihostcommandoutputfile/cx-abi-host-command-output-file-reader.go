package cxabihostcommandoutputfile

import (
	"bytes"
	"encoding/binary"
	"fmt"

	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
)

// CxAbiHostCommandOutputFileReader executes a run from the output file of an earlier one. It opens no file.
// A command that differs from the output file ends the program.
type CxAbiHostCommandOutputFileReader struct {
	cxAbiHostCommandOutputFileReaderInnerHost    cxabi.CxAbiHost
	cxAbiHostCommandOutputFileReaderEntries      []byte
	cxAbiHostCommandOutputFileReaderAddresses    bufferAddresses
	cxAbiHostCommandOutputFileReaderContexts     cxAbiLlmContextTokenPlaces
	cxAbiHostCommandOutputFileReaderCommandCount int64
	cxAbiHostCommandOutputFileReaderError        error
}

// CxAbiHostCommandOutputFileReaderMakeFof returns a host that gives the outputs of outputFile. inner runs the
// commands that reach nothing outside the program, to compare them.
func CxAbiHostCommandOutputFileReaderMakeFof(inner cxabi.CxAbiHost, outputFile []byte) (*CxAbiHostCommandOutputFileReader, error) {
	entries, found := bytes.CutPrefix(outputFile, []byte(commandOutputFileHeader))
	if !found {
		return nil, cxAbiHostCommandOutputFileError("it is not a command output file of this version")
	}
	if err := cxAbiHostCommandOutputFileEntriesCheck(entries); err != nil {
		return nil, err
	}
	return &CxAbiHostCommandOutputFileReader{cxAbiHostCommandOutputFileReaderInnerHost: inner, cxAbiHostCommandOutputFileReaderEntries: entries}, nil
}

// CxAbiHostCommandExecuteFon executes command, false when it differs from the output file.
func (host *CxAbiHostCommandOutputFileReader) CxAbiHostCommandExecuteFon(command cxabi.CxAbiCommandStructBytes, bufferMemory []byte) bool {
	if host.cxAbiHostCommandOutputFileReaderError == nil {
		host.cxAbiHostCommandOutputFileReaderError = host.cxAbiHostCommandOutputFileReaderCommandOutputRead(command, bufferMemory)
	}
	return host.cxAbiHostCommandOutputFileReaderError == nil
}

func (host *CxAbiHostCommandOutputFileReader) cxAbiHostCommandOutputFileReaderCommandOutputRead(command cxabi.CxAbiCommandStructBytes, bufferMemory []byte) error {
	host.cxAbiHostCommandOutputFileReaderCommandCount++
	commandType := command.CxAbiCommandStructTypeCodeReadFof()
	entry := host.cxAbiHostCommandOutputFileReaderEntries
	outputFileCommandType := cxabi.CxAbiCommandStructTypeCode(binary.LittleEndian.Uint16(entry))
	if outputFileCommandType != commandType {
		return cxAbiHostCommandOutputFileError(fmt.Sprintf("command %d is %s, the output file has %s", host.cxAbiHostCommandOutputFileReaderCommandCount, commandNameOf(commandType), commandNameOf(outputFileCommandType)))
	}
	inputs := host.cxAbiHostCommandOutputFileReaderContexts.tokenChecksum(host.cxAbiHostCommandOutputFileReaderAddresses.inputChecksum(command, bufferMemory), command, bufferMemory)
	if inputs != binary.LittleEndian.Uint32(entry[2:]) {
		return cxAbiHostCommandOutputFileError(fmt.Sprintf("command %d, %s, has other inputs than the output file", host.cxAbiHostCommandOutputFileReaderCommandCount, commandNameOf(commandType)))
	}
	outputs := commandOutputs(command)
	outputFileOutputs := entry[cxAbiHostCommandOutputFileEntryHeaderSizeBytes : cxAbiHostCommandOutputFileEntryHeaderSizeBytes+len(outputs)]
	outputFileErrorCode := cxabi.CxAbiCommandStructErrorCode(binary.LittleEndian.Uint64(entry[10:]))
	host.cxAbiHostCommandOutputFileReaderEntries = entry[cxAbiHostCommandOutputFileEntryHeaderSizeBytes+len(outputs):]
	if commandComputed(commandType) {
		if !host.cxAbiHostCommandOutputFileReaderInnerHost.CxAbiHostCommandExecuteFon(command, bufferMemory) {
			return cxAbiHostCommandOutputFileError(fmt.Sprintf("command %d, %s, did not run", host.cxAbiHostCommandOutputFileReaderCommandCount, commandNameOf(commandType)))
		}
		if command.CxAbiCommandStructErrorCodeReadFof() != outputFileErrorCode || !bytes.Equal(outputs, outputFileOutputs) || outputChecksum(command) != binary.LittleEndian.Uint32(entry[6:]) {
			return cxAbiHostCommandOutputFileError(fmt.Sprintf("command %d, %s, gives another result than the output file", host.cxAbiHostCommandOutputFileReaderCommandCount, commandNameOf(commandType)))
		}
		host.cxAbiHostCommandOutputFileReaderAddresses.bufferAddressLearn(command)
		return nil
	}
	copy(outputs, outputFileOutputs)
	command.CxAbiCommandStructErrorCodeWriteFon(outputFileErrorCode)
	host.cxAbiHostCommandOutputFileReaderContexts.cxAbiLlmContextTokenPlaceLearn(command)
	host.cxAbiHostCommandOutputFileReaderEntries = host.cxAbiHostCommandOutputFileReaderContexts.commandTokensReplay(host.cxAbiHostCommandOutputFileReaderEntries, command, bufferMemory)
	if commandType == cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorReadBytesToByteBuffer {
		byteCount := command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructOsFileDescriptorReadBytesToByteBufferOutputOsFileByteCountReadOffset)
		copy(host.cxAbiHostCommandOutputFileReaderAddresses.fileBytes(command, byteCount, bufferMemory), host.cxAbiHostCommandOutputFileReaderEntries[:byteCount])
		host.cxAbiHostCommandOutputFileReaderEntries = host.cxAbiHostCommandOutputFileReaderEntries[byteCount:]
	}
	return nil
}

// CxAbiHostCommandOutputFileReaderDifferenceReadFof returns how the run differed from the output file, nil when it made
// every command of it.
func (host *CxAbiHostCommandOutputFileReader) CxAbiHostCommandOutputFileReaderDifferenceReadFof() error {
	if host.cxAbiHostCommandOutputFileReaderError == nil && binary.LittleEndian.Uint16(host.cxAbiHostCommandOutputFileReaderEntries) != cxAbiHostCommandOutputFileEntryEnd {
		return cxAbiHostCommandOutputFileError(fmt.Sprintf("the program ended after %d commands, before the output file", host.cxAbiHostCommandOutputFileReaderCommandCount))
	}
	return host.cxAbiHostCommandOutputFileReaderError
}

// commandNameOf returns the name of commandType for a message.
func commandNameOf(commandType cxabi.CxAbiCommandStructTypeCode) cxabi.CxAbiCommandStructNameText {
	if commandType == cxAbiHostCommandOutputFileEntryEnd {
		return "its end"
	}
	return cxabi.CxAbiCommandStructDefinitionFindFof(commandType).CxAbiCommandStructDefinitionNameText
}
