package cxabihostanswerfile

import (
	"encoding/binary"
	"fmt"

	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
)

// cxAbiHostAnswerFileEntriesCheck walks the entries of a record once, so that a replay can
// read them without a check of their size. A record without its end is refused.
func cxAbiHostAnswerFileEntriesCheck(entries []byte) error {
	for commandCount := uint64(0); ; commandCount++ {
		if len(entries) < cxAbiHostAnswerFileEntryTypeSizeBytes {
			return cxAbiHostAnswerFileError("the record is cut off")
		}
		commandType := cxabi.CxAbiCommandStructTypeCode(binary.LittleEndian.Uint16(entries))
		if commandType == cxAbiHostAnswerFileEntryEnd {
			if len(entries) != cxAbiHostAnswerFileEntryTypeSizeBytes+cxAbiHostAnswerFileFieldSizeBytes || binary.LittleEndian.Uint64(entries[cxAbiHostAnswerFileEntryTypeSizeBytes:]) != commandCount {
				return cxAbiHostAnswerFileError("the end of the record is damaged")
			}
			return nil
		}
		if cxabi.CxAbiCommandStructDefinitionFindFof(commandType) == nil {
			return cxAbiHostAnswerFileError(fmt.Sprintf("the record has a command of unknown type %#x", uint16(commandType)))
		}
		sizeBytes := cxAbiHostAnswerFileEntryHeaderSizeBytes + cxabi.CxAbiCommandStructFixedSizeBytesTable[commandType.CxAbiCommandStructTypeCodeTableIndexReadFof()] - commandInputsEnd(commandType)
		if len(entries) < sizeBytes {
			return cxAbiHostAnswerFileError("the record is cut off")
		}
		if commandType == cxabi.CxAbiCommandStructTypeCodeFileBytesRead {
			byteCount := int64(binary.LittleEndian.Uint64(entries[cxAbiHostAnswerFileEntryHeaderSizeBytes:]))
			if byteCount < 0 || byteCount > int64(len(entries)-sizeBytes) {
				return cxAbiHostAnswerFileError("the record is cut off")
			}
			sizeBytes += int(byteCount)
		}
		if commandTokensRecorded(commandType) {
			tokens := entries[sizeBytes:]
			if len(tokens) < cxAbiHostAnswerFileTokensSizeBytes || uint64(binary.LittleEndian.Uint32(tokens)) > uint64(len(tokens)-cxAbiHostAnswerFileTokensSizeBytes) {
				return cxAbiHostAnswerFileError("the record is cut off")
			}
			sizeBytes += cxAbiHostAnswerFileTokensSizeBytes + int(binary.LittleEndian.Uint32(tokens))
		}
		entries = entries[sizeBytes:]
	}
}
