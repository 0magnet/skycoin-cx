package cxabihostcommandoutputfile

import (
	"encoding/binary"
	"io"

	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
)

// cxAbiHostCommandOutputFileWriterWriteSizeBytes is how much of an output file is kept before it is written.
const cxAbiHostCommandOutputFileWriterWriteSizeBytes = 1 << 16

// CxAbiHostCommandOutputFileWriter runs every command on another host and writes its outputs.
type CxAbiHostCommandOutputFileWriter struct {
	cxAbiHostCommandOutputFileWriterInnerHost    cxabi.CxAbiHost
	cxAbiHostCommandOutputFileWriterInnerWait    cxabi.CxAbiHostClockWait
	cxAbiHostCommandOutputFileWriterInnerDecode  cxabi.CxAbiHostLlmDecodeWait
	cxAbiHostCommandOutputFileWriterWriter       io.Writer
	cxAbiHostCommandOutputFileWriterEntries      []byte
	cxAbiHostCommandOutputFileWriterAddresses    bufferAddresses
	cxAbiHostCommandOutputFileWriterContexts     cxAbiLlmContextTokenPlaces
	cxAbiHostCommandOutputFileWriterCommandCount int64
	cxAbiHostCommandOutputFileWriterError        error
}

// CxAbiHostCommandOutputFileWriterMakeFof returns a host that runs commands on inner and writes the
// outputs to writer. CxAbiHostCommandOutputFileWriterEndWriteFon must follow the run.
func CxAbiHostCommandOutputFileWriterMakeFof(inner cxabi.CxAbiHost, writer io.Writer) *CxAbiHostCommandOutputFileWriter {
	innerWait, _ := inner.(cxabi.CxAbiHostClockWait)
	innerDecode, _ := inner.(cxabi.CxAbiHostLlmDecodeWait)
	return &CxAbiHostCommandOutputFileWriter{cxAbiHostCommandOutputFileWriterInnerHost: inner, cxAbiHostCommandOutputFileWriterInnerWait: innerWait, cxAbiHostCommandOutputFileWriterInnerDecode: innerDecode, cxAbiHostCommandOutputFileWriterWriter: writer, cxAbiHostCommandOutputFileWriterEntries: []byte(commandOutputFileHeader)}
}

// CxAbiHostCommandExecuteFon runs command and adds its entry. It keeps the first write error.
func (host *CxAbiHostCommandOutputFileWriter) CxAbiHostCommandExecuteFon(command cxabi.CxAbiCommandStructBytes, bufferMemory []byte) bool {
	inputs := host.cxAbiHostCommandOutputFileWriterContexts.tokenChecksum(host.cxAbiHostCommandOutputFileWriterAddresses.inputChecksum(command, bufferMemory), command, bufferMemory)
	if !host.cxAbiHostCommandOutputFileWriterInnerHost.CxAbiHostCommandExecuteFon(command, bufferMemory) {
		return false
	}
	host.cxAbiHostCommandOutputFileWriterAddresses.bufferAddressLearn(command)
	host.cxAbiHostCommandOutputFileWriterContexts.cxAbiLlmContextTokenPlaceLearn(command)
	host.cxAbiHostCommandOutputFileWriterEntries = cxAbiHostCommandOutputFileEntryAppend(host.cxAbiHostCommandOutputFileWriterEntries, command, inputs)
	if command.CxAbiCommandStructTypeCodeReadFof() == cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorReadBytesToByteBuffer {
		host.cxAbiHostCommandOutputFileWriterEntries = append(host.cxAbiHostCommandOutputFileWriterEntries, host.cxAbiHostCommandOutputFileWriterAddresses.fileBytes(command, command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructOsFileDescriptorReadBytesToByteBufferOutputOsFileByteCountReadOffset), bufferMemory)...)
	}
	host.cxAbiHostCommandOutputFileWriterEntries = host.cxAbiHostCommandOutputFileWriterContexts.commandTokensAppend(host.cxAbiHostCommandOutputFileWriterEntries, command, bufferMemory)
	host.cxAbiHostCommandOutputFileWriterCommandCount++
	if len(host.cxAbiHostCommandOutputFileWriterEntries) >= cxAbiHostCommandOutputFileWriterWriteSizeBytes {
		host.cxAbiHostCommandOutputFileWriterEntriesWrite()
	}
	return true
}

func (host *CxAbiHostCommandOutputFileWriter) cxAbiHostCommandOutputFileWriterEntriesWrite() {
	if host.cxAbiHostCommandOutputFileWriterError == nil {
		_, host.cxAbiHostCommandOutputFileWriterError = host.cxAbiHostCommandOutputFileWriterWriter.Write(host.cxAbiHostCommandOutputFileWriterEntries)
	}
	host.cxAbiHostCommandOutputFileWriterEntries = host.cxAbiHostCommandOutputFileWriterEntries[:0]
}

// CxAbiHostCommandOutputFileWriterEndWriteFon writes the rest and the end of the output file, without which a
// replay refuses it, and returns the first write error.
func (host *CxAbiHostCommandOutputFileWriter) CxAbiHostCommandOutputFileWriterEndWriteFon() error {
	host.cxAbiHostCommandOutputFileWriterEntries = binary.LittleEndian.AppendUint16(host.cxAbiHostCommandOutputFileWriterEntries, cxAbiHostCommandOutputFileEntryEnd)
	host.cxAbiHostCommandOutputFileWriterEntries = binary.LittleEndian.AppendUint64(host.cxAbiHostCommandOutputFileWriterEntries, uint64(host.cxAbiHostCommandOutputFileWriterCommandCount))
	host.cxAbiHostCommandOutputFileWriterEntriesWrite()
	return host.cxAbiHostCommandOutputFileWriterError
}

// CxAbiHostProgramRunStateStartFon returns the state of a new run, which the inner host
// may keep.
func (host *CxAbiHostCommandOutputFileWriter) CxAbiHostProgramRunStateStartFon() *cxabi.CxAbiProgramRunState {
	return cxabi.CxAbiHostProgramRunStateStartFon(host.cxAbiHostCommandOutputFileWriterInnerHost)
}
