// Package cxabihostcommandoutputfile writes the outputs of the commands of the CX host ABI of one run and
// replays them, docs/CxHostAbi.md. Both are a cxabi.CxAbiHost around another.
package cxabihostcommandoutputfile

import (
	"encoding/binary"
	"hash/crc32"

	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
)

// commandOutputFileHeader starts a outputFile. Its number changes with the layout.
const commandOutputFileHeader = "cx-host-abi record 1\n"

// An entry is the command type as u16, the checksum of the inputs and of the
// output bytes as u32, the error and the outputs as i64, all little endian. The
// bytes that a command read from outside or the tokens of a decode follow. The last entry
// is cxAbiHostCommandOutputFileEntryEnd and the count of commands as i64.
const (
	cxAbiHostCommandOutputFileEntryEnd             = 0
	cxAbiHostCommandOutputFileEntryTypeSizeBytes   = 2
	cxAbiHostCommandOutputFileEntryHeaderSizeBytes = cxAbiHostCommandOutputFileEntryTypeSizeBytes + 4 + 4 + 8
	cxAbiHostCommandOutputFileFieldSizeBytes       = 8
)

// cxAbiHostCommandOutputFileChecksumTable is the polynomial that processors compute. Read only.
var cxAbiHostCommandOutputFileChecksumTable = crc32.MakeTable(crc32.Castagnoli)

// bufferAddresses holds the address of each buffer, learned from
// byte-buffer_create, so that the bytes a file command moves can be found.
type bufferAddresses [cxabi.CxAbiBufferCountMaximum]int64

// bufferAddressLearn keeps the address a byte-buffer_create gave.
func (addresses *bufferAddresses) bufferAddressLearn(command cxabi.CxAbiCommandStructBytes) {
	if command.CxAbiCommandStructTypeCodeReadFof() == cxabi.CxAbiCommandStructTypeCodeByteBufferCreate && command.CxAbiCommandStructErrorCodeReadFof() == cxabi.CxAbiCommandStructErrorCodeNone {
		addresses[uint32(command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructByteBufferCreateOutputByteBufferGidOffset))%cxabi.CxAbiBufferCountMaximum] = command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructByteBufferCreateOutputByteBufferFirstByteOffsetFromByteBufferMemoryStartOffset)
	}
}

// hostBytes returns byteCount bytes of the byte buffer that command names, or of the struct of
// a command that reads into it, nil when they lie outside.
func (addresses *bufferAddresses) hostBytes(command cxabi.CxAbiCommandStructBytes, byteCount int64, bufferMemory []byte) []byte {
	if command.CxAbiCommandStructTypeCodeReadFof() == cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorReadBytesToCommandStruct {
		content := command[cxabi.CxAbiCommandStructOsFileDescriptorReadBytesToCommandStructOutputOsFileBytesReadOffset:]
		if byteCount < 0 || byteCount > int64(len(content)) {
			return nil
		}
		return content[:byteCount]
	}
	gidOffset := bufferGidOffset(command.CxAbiCommandStructTypeCodeReadFof())
	index := uint32(command.CxAbiCommandStructFieldReadFof(gidOffset))
	position := command.CxAbiCommandStructFieldReadFof(gidOffset + cxabi.CxAbiCommandStructFieldSizeBytes)
	memoryBytes := int64(len(bufferMemory))
	if index >= cxabi.CxAbiBufferCountMaximum || position < 0 || position > memoryBytes || byteCount < 0 || byteCount > memoryBytes {
		return nil
	}
	start := addresses[index] + position
	if start+byteCount > memoryBytes {
		return nil
	}
	return bufferMemory[start : start+byteCount]
}

// inputChecksum covers the type, the input fields and the input bytes, those of
// the buffer for a write to a file.
func (addresses *bufferAddresses) inputChecksum(command cxabi.CxAbiCommandStructBytes, bufferMemory []byte) uint32 {
	commandType := command.CxAbiCommandStructTypeCodeReadFof()
	fieldsEnd := commandInputsEnd(commandType)
	checksum := crc32.Update(uint32(commandType), cxAbiHostCommandOutputFileChecksumTable, command[cxabi.CxAbiCommandStructHeaderSizeBytes:fieldsEnd])
	switch {
	case commandType.CxAbiCommandStructTypeCodeInputBytesCheckFof():
		checksum = crc32.Update(checksum, cxAbiHostCommandOutputFileChecksumTable, command[cxabi.CxAbiCommandStructFixedSizeBytesTable[commandType.CxAbiCommandStructTypeCodeTableIndexReadFof()]:])
	case commandType == cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorWriteBytesFromByteBuffer:
		checksum = crc32.Update(checksum, cxAbiHostCommandOutputFileChecksumTable, addresses.hostBytes(command, command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructOsFileDescriptorWriteBytesFromByteBufferInputOsFileByteCountToWriteOffset), bufferMemory))
	}
	return checksum
}

// outputChecksum covers the bytes byte-buffer_read-bytes-to-command-struct gives, 0 for a command
// without output bytes.
func outputChecksum(command cxabi.CxAbiCommandStructBytes) uint32 {
	if command.CxAbiCommandStructTypeCodeReadFof() != cxabi.CxAbiCommandStructTypeCodeByteBufferReadBytesToCommandStruct {
		return 0
	}
	return crc32.Checksum(command[cxabi.CxAbiCommandStructByteBufferReadBytesToCommandStructOutputByteBufferBytesReadOffset:], cxAbiHostCommandOutputFileChecksumTable)
}

func commandInputsEnd(commandType cxabi.CxAbiCommandStructTypeCode) int {
	return cxabi.CxAbiCommandStructHeaderSizeBytes + cxabi.CxAbiCommandStructFieldSizeBytes*cxabi.CxAbiCommandStructInputFieldCountTable[commandType.CxAbiCommandStructTypeCodeTableIndexReadFof()]
}

// commandOutputs returns the output fields of command.
func commandOutputs(command cxabi.CxAbiCommandStructBytes) []byte {
	commandType := command.CxAbiCommandStructTypeCodeReadFof()
	return command[commandInputsEnd(commandType):cxabi.CxAbiCommandStructFixedSizeBytesTable[commandType.CxAbiCommandStructTypeCodeTableIndexReadFof()]]
}

// commandComputed reports a command whose outputs follow from the run alone, so
// a replay computes them. The outputs of every other command come from outside.
func commandComputed(commandType cxabi.CxAbiCommandStructTypeCode) bool {
	switch commandType {
	case cxabi.CxAbiCommandStructTypeCodeCommandStructTestCalculateI64SumAndProduct, cxabi.CxAbiCommandStructTypeCodeStringCreate, cxabi.CxAbiCommandStructTypeCodeStringRemoveReference,
		cxabi.CxAbiCommandStructTypeCodeByteBufferCreate, cxabi.CxAbiCommandStructTypeCodeByteBufferAddReference, cxabi.CxAbiCommandStructTypeCodeByteBufferRemoveReference,
		cxabi.CxAbiCommandStructTypeCodeByteBufferWriteBytesFromCommandStruct, cxabi.CxAbiCommandStructTypeCodeByteBufferReadBytesToCommandStruct:
		return true
	}
	return false
}

// cxAbiHostCommandOutputFileEntryAppend appends the entry of command, which ran, to buffer.
func cxAbiHostCommandOutputFileEntryAppend(buffer []byte, command cxabi.CxAbiCommandStructBytes, inputs uint32) []byte {
	buffer = binary.LittleEndian.AppendUint16(buffer, uint16(command.CxAbiCommandStructTypeCodeReadFof()))
	buffer = binary.LittleEndian.AppendUint32(buffer, inputs)
	buffer = binary.LittleEndian.AppendUint32(buffer, outputChecksum(command))
	buffer = binary.LittleEndian.AppendUint64(buffer, uint64(command.CxAbiCommandStructErrorCodeReadFof()))
	return append(buffer, commandOutputs(command)...)
}
