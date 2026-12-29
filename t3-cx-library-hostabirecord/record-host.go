package hostabirecord

import (
	"encoding/binary"
	"io"

	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
)

// recordHostWriteSizeBytes is how much of a record is kept before it is written.
const recordHostWriteSizeBytes = 1 << 16

// RecordHost runs every command on another host and writes what it answered.
type RecordHost struct {
	recordHostInner        hostabi.CommandHost
	recordHostInnerWait    hostabi.CommandWaitHost
	recordHostInnerDecode  hostabi.CommandDecodeHost
	recordHostWriter       io.Writer
	recordHostEntries      []byte
	recordHostAddresses    bufferAddresses
	recordHostContexts     contextTokenPlaces
	recordHostCommandCount int64
	recordHostError        error
}

// RecordHostMake returns a host that runs commands on inner and writes their
// record to writer. RecordHostEnd must follow the run.
func RecordHostMake(inner hostabi.CommandHost, writer io.Writer) *RecordHost {
	innerWait, _ := inner.(hostabi.CommandWaitHost)
	innerDecode, _ := inner.(hostabi.CommandDecodeHost)
	return &RecordHost{recordHostInner: inner, recordHostInnerWait: innerWait, recordHostInnerDecode: innerDecode, recordHostWriter: writer, recordHostEntries: []byte(recordHeader)}
}

// CommandHostRun runs command and adds its entry. It keeps the first write error.
func (host *RecordHost) CommandHostRun(command hostabi.Command, bufferMemory []byte) bool {
	inputs := host.recordHostContexts.tokenChecksum(host.recordHostAddresses.inputChecksum(command, bufferMemory), command, bufferMemory)
	if !host.recordHostInner.CommandHostRun(command, bufferMemory) {
		return false
	}
	host.recordHostAddresses.bufferAddressLearn(command)
	host.recordHostContexts.contextTokenPlaceLearn(command)
	host.recordHostEntries = recordEntryAppend(host.recordHostEntries, command, inputs)
	if command.CommandTypeOf() == hostabi.CommandTypeFileBytesRead {
		host.recordHostEntries = append(host.recordHostEntries, host.recordHostAddresses.fileBytes(command, command.CommandField(hostabi.FileBytesReadByteCountReadOffset), bufferMemory)...)
	}
	host.recordHostEntries = host.recordHostContexts.commandTokensAppend(host.recordHostEntries, command, bufferMemory)
	host.recordHostCommandCount++
	if len(host.recordHostEntries) >= recordHostWriteSizeBytes {
		host.recordHostEntriesWrite()
	}
	return true
}

func (host *RecordHost) recordHostEntriesWrite() {
	if host.recordHostError == nil {
		_, host.recordHostError = host.recordHostWriter.Write(host.recordHostEntries)
	}
	host.recordHostEntries = host.recordHostEntries[:0]
}

// RecordHostEnd writes the rest and the end of the record, without which a
// replay refuses it, and returns the first write error.
func (host *RecordHost) RecordHostEnd() error {
	host.recordHostEntries = binary.LittleEndian.AppendUint16(host.recordHostEntries, recordEntryEnd)
	host.recordHostEntries = binary.LittleEndian.AppendUint64(host.recordHostEntries, uint64(host.recordHostCommandCount))
	host.recordHostEntriesWrite()
	return host.recordHostError
}
