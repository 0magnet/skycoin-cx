package cxabihostcommandoutputfile

import (
	"encoding/binary"
	"fmt"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
)

// cxAbiHostCommandOutputFileEntriesCheck walks the entries of an output file once, so that a replay can
// read them without a check of their size. An output file without its end is refused.
func cxAbiHostCommandOutputFileEntriesCheck(entries []byte) error {
	for commandCount := uint64(0); ; commandCount++ {
		if len(entries) < cxAbiHostCommandOutputFileEntryTypeSizeBytes {
			return cxAbiHostCommandOutputFileError("the output file is cut off")
		}
		commandType := cxabi.CxAbiCommandStructTypeCode(binary.LittleEndian.Uint16(entries))
		if commandType == cxAbiHostCommandOutputFileEntryEnd {
			if len(entries) != cxAbiHostCommandOutputFileEntryTypeSizeBytes+cxAbiHostCommandOutputFileFieldSizeBytes || binary.LittleEndian.Uint64(entries[cxAbiHostCommandOutputFileEntryTypeSizeBytes:]) != commandCount {
				return cxAbiHostCommandOutputFileError("the end of the output file is damaged")
			}
			return nil
		}
		if cxabi.CxAbiCommandStructDefinitionFindFof(commandType) == nil {
			return cxAbiHostCommandOutputFileError(fmt.Sprintf("the output file has a command of unknown type %#x", uint16(commandType)))
		}
		sizeBytes := cxAbiHostCommandOutputFileEntryHeaderSizeBytes + cxabi.CxAbiCommandStructFixedSizeBytesTable[commandType.CxAbiCommandStructTypeCodeTableIndexReadFof()] - commandInputsEnd(commandType)
		if len(entries) < sizeBytes {
			return cxAbiHostCommandOutputFileError("the output file is cut off")
		}
		if countOffset := hostBytesReadCountOffset(commandType); countOffset != 0 {
			byteCount := int64(binary.LittleEndian.Uint64(entries[cxAbiHostCommandOutputFileEntryHeaderSizeBytes+countOffset-commandInputsEnd(commandType):]))
			if byteCount < 0 || byteCount > int64(len(entries)-sizeBytes) {
				return cxAbiHostCommandOutputFileError("the output file is cut off")
			}
			sizeBytes += int(byteCount)
		}
		if commandTokensWritten(commandType) {
			tokens := entries[sizeBytes:]
			if len(tokens) < cxAbiHostCommandOutputFileTokensSizeBytes || uint64(binary.LittleEndian.Uint32(tokens)) > uint64(len(tokens)-cxAbiHostCommandOutputFileTokensSizeBytes) {
				return cxAbiHostCommandOutputFileError("the output file is cut off")
			}
			sizeBytes += cxAbiHostCommandOutputFileTokensSizeBytes + int(binary.LittleEndian.Uint32(tokens))
		}
		entries = entries[sizeBytes:]
	}
}
