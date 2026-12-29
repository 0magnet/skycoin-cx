package cxabihostanswerfile

import (
	"encoding/binary"
	"io"

	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
)

// cxAbiHostAnswerFileWriterWriteSizeBytes is how much of a record is kept before it is written.
const cxAbiHostAnswerFileWriterWriteSizeBytes = 1 << 16

// CxAbiHostAnswerFileWriter runs every command on another host and writes what it answered.
type CxAbiHostAnswerFileWriter struct {
	cxAbiHostAnswerFileWriterInnerHost    cxabi.CxAbiHost
	cxAbiHostAnswerFileWriterInnerWait    cxabi.CxAbiHostClockWait
	cxAbiHostAnswerFileWriterInnerDecode  cxabi.CxAbiHostLlmDecodeWait
	cxAbiHostAnswerFileWriterWriter       io.Writer
	cxAbiHostAnswerFileWriterEntries      []byte
	cxAbiHostAnswerFileWriterAddresses    bufferAddresses
	cxAbiHostAnswerFileWriterContexts     cxAbiLlmContextTokenPlaces
	cxAbiHostAnswerFileWriterCommandCount int64
	cxAbiHostAnswerFileWriterError        error
}

// CxAbiHostAnswerFileWriterMakeFof returns a host that runs commands on inner and writes their
// record to writer. CxAbiHostAnswerFileWriterEndWriteFon must follow the run.
func CxAbiHostAnswerFileWriterMakeFof(inner cxabi.CxAbiHost, writer io.Writer) *CxAbiHostAnswerFileWriter {
	innerWait, _ := inner.(cxabi.CxAbiHostClockWait)
	innerDecode, _ := inner.(cxabi.CxAbiHostLlmDecodeWait)
	return &CxAbiHostAnswerFileWriter{cxAbiHostAnswerFileWriterInnerHost: inner, cxAbiHostAnswerFileWriterInnerWait: innerWait, cxAbiHostAnswerFileWriterInnerDecode: innerDecode, cxAbiHostAnswerFileWriterWriter: writer, cxAbiHostAnswerFileWriterEntries: []byte(recordHeader)}
}

// CxAbiHostCommandStructAnswerFon runs command and adds its entry. It keeps the first write error.
func (host *CxAbiHostAnswerFileWriter) CxAbiHostCommandStructAnswerFon(command cxabi.CxAbiCommandStructBytes, bufferMemory []byte) bool {
	inputs := host.cxAbiHostAnswerFileWriterContexts.tokenChecksum(host.cxAbiHostAnswerFileWriterAddresses.inputChecksum(command, bufferMemory), command, bufferMemory)
	if !host.cxAbiHostAnswerFileWriterInnerHost.CxAbiHostCommandStructAnswerFon(command, bufferMemory) {
		return false
	}
	host.cxAbiHostAnswerFileWriterAddresses.bufferAddressLearn(command)
	host.cxAbiHostAnswerFileWriterContexts.cxAbiLlmContextTokenPlaceLearn(command)
	host.cxAbiHostAnswerFileWriterEntries = cxAbiHostAnswerFileEntryAppend(host.cxAbiHostAnswerFileWriterEntries, command, inputs)
	if command.CxAbiCommandStructTypeCodeReadFof() == cxabi.CxAbiCommandStructTypeCodeFileBytesRead {
		host.cxAbiHostAnswerFileWriterEntries = append(host.cxAbiHostAnswerFileWriterEntries, host.cxAbiHostAnswerFileWriterAddresses.fileBytes(command, command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructFileBytesReadByteCountReadOffset), bufferMemory)...)
	}
	host.cxAbiHostAnswerFileWriterEntries = host.cxAbiHostAnswerFileWriterContexts.commandTokensAppend(host.cxAbiHostAnswerFileWriterEntries, command, bufferMemory)
	host.cxAbiHostAnswerFileWriterCommandCount++
	if len(host.cxAbiHostAnswerFileWriterEntries) >= cxAbiHostAnswerFileWriterWriteSizeBytes {
		host.cxAbiHostAnswerFileWriterEntriesWrite()
	}
	return true
}

func (host *CxAbiHostAnswerFileWriter) cxAbiHostAnswerFileWriterEntriesWrite() {
	if host.cxAbiHostAnswerFileWriterError == nil {
		_, host.cxAbiHostAnswerFileWriterError = host.cxAbiHostAnswerFileWriterWriter.Write(host.cxAbiHostAnswerFileWriterEntries)
	}
	host.cxAbiHostAnswerFileWriterEntries = host.cxAbiHostAnswerFileWriterEntries[:0]
}

// CxAbiHostAnswerFileWriterEndWriteFon writes the rest and the end of the record, without which a
// replay refuses it, and returns the first write error.
func (host *CxAbiHostAnswerFileWriter) CxAbiHostAnswerFileWriterEndWriteFon() error {
	host.cxAbiHostAnswerFileWriterEntries = binary.LittleEndian.AppendUint16(host.cxAbiHostAnswerFileWriterEntries, cxAbiHostAnswerFileEntryEnd)
	host.cxAbiHostAnswerFileWriterEntries = binary.LittleEndian.AppendUint64(host.cxAbiHostAnswerFileWriterEntries, uint64(host.cxAbiHostAnswerFileWriterCommandCount))
	host.cxAbiHostAnswerFileWriterEntriesWrite()
	return host.cxAbiHostAnswerFileWriterError
}

// CxAbiHostProgramRunStateStartFon returns the state of a new run, which the inner host
// may keep.
func (host *CxAbiHostAnswerFileWriter) CxAbiHostProgramRunStateStartFon() *cxabi.CxAbiProgramRunState {
	return cxabi.CxAbiHostProgramRunStateStartFon(host.cxAbiHostAnswerFileWriterInnerHost)
}
