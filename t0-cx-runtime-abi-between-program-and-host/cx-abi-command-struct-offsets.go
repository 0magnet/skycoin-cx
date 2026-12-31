package cxabi

// The type of each command and the offsets of its fields.
const (
	CxAbiCommandStructTypeCodeCommandStructTestCalculateI64SumAndProduct                                              CxAbiCommandStructTypeCode = 0x0001
	CxAbiCommandStructCommandStructTestCalculateI64SumAndProductInputI64LeftOperandOffset                                                        = 16
	CxAbiCommandStructCommandStructTestCalculateI64SumAndProductInputI64RightOperandOffset                                                       = 24
	CxAbiCommandStructCommandStructTestCalculateI64SumAndProductOutputI64SumOffset                                                               = 32
	CxAbiCommandStructCommandStructTestCalculateI64SumAndProductOutputI64ProductOffset                                                           = 40
	CxAbiCommandStructTypeCodeStringCreate                                                                            CxAbiCommandStructTypeCode = 0x8002
	CxAbiCommandStructStringCreateInputStringByteCountOffset                                                                                     = 16
	CxAbiCommandStructStringCreateOutputStringGidOffset                                                                                          = 24
	CxAbiCommandStructStringCreateInputStringBytesOffset                                                                                         = 32
	CxAbiCommandStructTypeCodeStringRemoveReference                                                                   CxAbiCommandStructTypeCode = 0x0003
	CxAbiCommandStructStringRemoveReferenceInputStringGidOffset                                                                                  = 16
	CxAbiCommandStructTypeCodeByteBufferCreate                                                                        CxAbiCommandStructTypeCode = 0x0004
	CxAbiCommandStructByteBufferCreateInputByteBufferByteCountOffset                                                                             = 16
	CxAbiCommandStructByteBufferCreateOutputByteBufferGidOffset                                                                                  = 24
	CxAbiCommandStructByteBufferCreateOutputByteBufferFirstByteOffsetFromByteBufferMemoryStartOffset                                             = 32
	CxAbiCommandStructTypeCodeByteBufferAddReference                                                                  CxAbiCommandStructTypeCode = 0x0005
	CxAbiCommandStructByteBufferAddReferenceInputByteBufferGidOffset                                                                             = 16
	CxAbiCommandStructTypeCodeByteBufferRemoveReference                                                               CxAbiCommandStructTypeCode = 0x0006
	CxAbiCommandStructByteBufferRemoveReferenceInputByteBufferGidOffset                                                                          = 16
	CxAbiCommandStructTypeCodeByteBufferWriteBytesFromCommandStruct                                                   CxAbiCommandStructTypeCode = 0x8007
	CxAbiCommandStructByteBufferWriteBytesFromCommandStructInputByteBufferGidOffset                                                              = 16
	CxAbiCommandStructByteBufferWriteBytesFromCommandStructInputByteBufferFirstByteOffsetFromByteBufferStartOffset                               = 24
	CxAbiCommandStructByteBufferWriteBytesFromCommandStructInputByteBufferByteCountToWriteOffset                                                 = 32
	CxAbiCommandStructByteBufferWriteBytesFromCommandStructInputByteBufferBytesToWriteOffset                                                     = 40
	CxAbiCommandStructTypeCodeByteBufferReadBytesToCommandStruct                                                      CxAbiCommandStructTypeCode = 0x8008
	CxAbiCommandStructByteBufferReadBytesToCommandStructInputByteBufferGidOffset                                                                 = 16
	CxAbiCommandStructByteBufferReadBytesToCommandStructInputByteBufferFirstByteOffsetFromByteBufferStartOffset                                  = 24
	CxAbiCommandStructByteBufferReadBytesToCommandStructInputByteBufferByteCountToReadOffset                                                     = 32
	CxAbiCommandStructByteBufferReadBytesToCommandStructOutputByteBufferBytesReadOffset                                                          = 40
	CxAbiCommandStructTypeCodeOsFileOpenWithReadAccess                                                                CxAbiCommandStructTypeCode = 0x0009
	CxAbiCommandStructOsFileOpenWithReadAccessInputOsFilePathStringGidOffset                                                                     = 16
	CxAbiCommandStructOsFileOpenWithReadAccessOutputOsFileDescriptorOffset                                                                       = 24
	CxAbiCommandStructTypeCodeOsFileOpenWithWriteAccess                                                               CxAbiCommandStructTypeCode = 0x000A
	CxAbiCommandStructOsFileOpenWithWriteAccessInputOsFilePathStringGidOffset                                                                    = 16
	CxAbiCommandStructOsFileOpenWithWriteAccessOutputOsFileDescriptorOffset                                                                      = 24
	CxAbiCommandStructTypeCodeOsFileOpenWithAppendAccess                                                              CxAbiCommandStructTypeCode = 0x000B
	CxAbiCommandStructOsFileOpenWithAppendAccessInputOsFilePathStringGidOffset                                                                   = 16
	CxAbiCommandStructOsFileOpenWithAppendAccessOutputOsFileDescriptorOffset                                                                     = 24
	CxAbiCommandStructTypeCodeOsFileCreate                                                                            CxAbiCommandStructTypeCode = 0x000C
	CxAbiCommandStructOsFileCreateInputOsFilePathStringGidOffset                                                                                 = 16
	CxAbiCommandStructOsFileCreateOutputOsFileDescriptorOffset                                                                                   = 24
	CxAbiCommandStructTypeCodeOsFileDescriptorClose                                                                   CxAbiCommandStructTypeCode = 0x000D
	CxAbiCommandStructOsFileDescriptorCloseInputOsFileDescriptorOffset                                                                           = 16
	CxAbiCommandStructTypeCodeOsFileDescriptorReadBytesToByteBuffer                                                   CxAbiCommandStructTypeCode = 0x000E
	CxAbiCommandStructOsFileDescriptorReadBytesToByteBufferInputOsFileDescriptorOffset                                                           = 16
	CxAbiCommandStructOsFileDescriptorReadBytesToByteBufferInputOsFileReadFirstByteOffsetFromFileStartOffset                                     = 24
	CxAbiCommandStructOsFileDescriptorReadBytesToByteBufferInputByteBufferGidOffset                                                              = 32
	CxAbiCommandStructOsFileDescriptorReadBytesToByteBufferInputByteBufferFirstByteOffsetFromByteBufferStartOffset                               = 40
	CxAbiCommandStructOsFileDescriptorReadBytesToByteBufferInputOsFileByteCountToReadOffset                                                      = 48
	CxAbiCommandStructOsFileDescriptorReadBytesToByteBufferOutputOsFileByteCountReadOffset                                                       = 56
	CxAbiCommandStructTypeCodeOsFileDescriptorWriteBytesFromByteBuffer                                                CxAbiCommandStructTypeCode = 0x000F
	CxAbiCommandStructOsFileDescriptorWriteBytesFromByteBufferInputOsFileDescriptorOffset                                                        = 16
	CxAbiCommandStructOsFileDescriptorWriteBytesFromByteBufferInputOsFileWriteFirstByteOffsetFromFileStartOffset                                 = 24
	CxAbiCommandStructOsFileDescriptorWriteBytesFromByteBufferInputByteBufferGidOffset                                                           = 32
	CxAbiCommandStructOsFileDescriptorWriteBytesFromByteBufferInputByteBufferFirstByteOffsetFromByteBufferStartOffset                            = 40
	CxAbiCommandStructOsFileDescriptorWriteBytesFromByteBufferInputOsFileByteCountToWriteOffset                                                  = 48
	CxAbiCommandStructOsFileDescriptorWriteBytesFromByteBufferOutputOsFileByteCountWrittenOffset                                                 = 56
	CxAbiCommandStructTypeCodeOsFileDescriptorReadFileByteCount                                                       CxAbiCommandStructTypeCode = 0x0010
	CxAbiCommandStructOsFileDescriptorReadFileByteCountInputOsFileDescriptorOffset                                                               = 16
	CxAbiCommandStructOsFileDescriptorReadFileByteCountOutputOsFileByteCountOffset                                                               = 24
	CxAbiCommandStructTypeCodeOsFileRemove                                                                            CxAbiCommandStructTypeCode = 0x0011
	CxAbiCommandStructOsFileRemoveInputOsFilePathStringGidOffset                                                                                 = 16
	CxAbiCommandStructTypeCodeOsDirectoryTreeCreate                                                                   CxAbiCommandStructTypeCode = 0x0012
	CxAbiCommandStructOsDirectoryTreeCreateInputOsDirectoryPathStringGidOffset                                                                   = 16
	CxAbiCommandStructTypeCodeOsDirectoryReadEntryNamesToByteBuffer                                                   CxAbiCommandStructTypeCode = 0x0013
	CxAbiCommandStructOsDirectoryReadEntryNamesToByteBufferInputOsDirectoryPathStringGidOffset                                                   = 16
	CxAbiCommandStructOsDirectoryReadEntryNamesToByteBufferInputByteBufferGidOffset                                                              = 24
	CxAbiCommandStructOsDirectoryReadEntryNamesToByteBufferInputByteBufferFirstByteOffsetFromByteBufferStartOffset                               = 32
	CxAbiCommandStructOsDirectoryReadEntryNamesToByteBufferInputOsDirectoryEntryNamesByteCountToReadOffset                                       = 40
	CxAbiCommandStructOsDirectoryReadEntryNamesToByteBufferOutputOsDirectoryEntryCountOffset                                                     = 48
	CxAbiCommandStructOsDirectoryReadEntryNamesToByteBufferOutputOsDirectoryEntryNamesByteCountReadOffset                                        = 56
	CxAbiCommandStructTypeCodeClockMonotonicReadNanoseconds                                                           CxAbiCommandStructTypeCode = 0x001A
	CxAbiCommandStructClockMonotonicReadNanosecondsOutputClockMonotonicNanosecondsSinceRunStartOffset                                            = 16
	CxAbiCommandStructTypeCodeRandomNumberGenerateI64                                                                 CxAbiCommandStructTypeCode = 0x001B
	CxAbiCommandStructRandomNumberGenerateI64OutputRandomNumberI64Offset                                                                         = 16
	CxAbiCommandStructTypeCodeClockWallReadNanoseconds                                                                CxAbiCommandStructTypeCode = 0x0029
	CxAbiCommandStructClockWallReadNanosecondsOutputClockWallNanosecondsSince1970UtcOffset                                                       = 16
	CxAbiCommandStructTypeCodeClockMonotonicWaitNanoseconds                                                           CxAbiCommandStructTypeCode = 0x002A
	CxAbiCommandStructClockMonotonicWaitNanosecondsInputClockMonotonicNanosecondsToWaitOffset                                                    = 16
	CxAbiCommandStructTypeCodeOsFileDescriptorSyncWrittenBytesToDisk                                                  CxAbiCommandStructTypeCode = 0x002B
	CxAbiCommandStructOsFileDescriptorSyncWrittenBytesToDiskInputOsFileDescriptorOffset                                                          = 16
	CxAbiCommandStructTypeCodeOsFileOpenWithReadWriteAccess                                                           CxAbiCommandStructTypeCode = 0x002C
	CxAbiCommandStructOsFileOpenWithReadWriteAccessInputOsFilePathStringGidOffset                                                                = 16
	CxAbiCommandStructOsFileOpenWithReadWriteAccessOutputOsFileDescriptorOffset                                                                  = 24
	CxAbiCommandStructTypeCodeOsDirectoryTreeRemove                                                                   CxAbiCommandStructTypeCode = 0x002D
	CxAbiCommandStructOsDirectoryTreeRemoveInputOsDirectoryPathStringGidOffset                                                                   = 16
	CxAbiCommandStructTypeCodeOsWorkingDirectoryReadPathToByteBuffer                                                  CxAbiCommandStructTypeCode = 0x002E
	CxAbiCommandStructOsWorkingDirectoryReadPathToByteBufferInputByteBufferGidOffset                                                             = 16
	CxAbiCommandStructOsWorkingDirectoryReadPathToByteBufferInputByteBufferFirstByteOffsetFromByteBufferStartOffset                              = 24
	CxAbiCommandStructOsWorkingDirectoryReadPathToByteBufferInputOsWorkingDirectoryPathByteCountToReadOffset                                     = 32
	CxAbiCommandStructOsWorkingDirectoryReadPathToByteBufferOutputOsWorkingDirectoryPathByteCountOffset                                          = 40
	CxAbiCommandStructOsWorkingDirectoryReadPathToByteBufferOutputOsWorkingDirectoryPathByteCountReadOffset                                      = 48
	CxAbiCommandStructTypeCodeOsFileDescriptorWriteBytesFromCommandStruct                                             CxAbiCommandStructTypeCode = 0x802F
	CxAbiCommandStructOsFileDescriptorWriteBytesFromCommandStructInputOsFileDescriptorOffset                                                     = 16
	CxAbiCommandStructOsFileDescriptorWriteBytesFromCommandStructInputOsFileWriteFirstByteOffsetFromFileStartOffset                              = 24
	CxAbiCommandStructOsFileDescriptorWriteBytesFromCommandStructInputOsFileByteCountToWriteOffset                                               = 32
	CxAbiCommandStructOsFileDescriptorWriteBytesFromCommandStructOutputOsFileByteCountWrittenOffset                                              = 40
	CxAbiCommandStructOsFileDescriptorWriteBytesFromCommandStructInputOsFileBytesToWriteOffset                                                   = 48
	CxAbiCommandStructTypeCodeOsFileDescriptorReadBytesToCommandStruct                                                CxAbiCommandStructTypeCode = 0x8030
	CxAbiCommandStructOsFileDescriptorReadBytesToCommandStructInputOsFileDescriptorOffset                                                        = 16
	CxAbiCommandStructOsFileDescriptorReadBytesToCommandStructInputOsFileReadFirstByteOffsetFromFileStartOffset                                  = 24
	CxAbiCommandStructOsFileDescriptorReadBytesToCommandStructInputOsFileByteCountToReadOffset                                                   = 32
	CxAbiCommandStructOsFileDescriptorReadBytesToCommandStructOutputOsFileByteCountReadOffset                                                    = 40
	CxAbiCommandStructOsFileDescriptorReadBytesToCommandStructOutputOsFileBytesReadOffset                                                        = 48
	CxAbiCommandStructTypeCodeStandardInputReadBytesToByteBuffer                                                      CxAbiCommandStructTypeCode = 0x0031
	CxAbiCommandStructStandardInputReadBytesToByteBufferInputByteBufferGidOffset                                                                 = 16
	CxAbiCommandStructStandardInputReadBytesToByteBufferInputByteBufferFirstByteOffsetFromByteBufferStartOffset                                  = 24
	CxAbiCommandStructStandardInputReadBytesToByteBufferInputStandardInputByteCountToReadOffset                                                  = 32
	CxAbiCommandStructStandardInputReadBytesToByteBufferOutputStandardInputByteCountReadOffset                                                   = 40
	CxAbiCommandStructTypeCodeStandardInputReadBytesToCommandStruct                                                   CxAbiCommandStructTypeCode = 0x8032
	CxAbiCommandStructStandardInputReadBytesToCommandStructInputStandardInputByteCountToReadOffset                                               = 16
	CxAbiCommandStructStandardInputReadBytesToCommandStructOutputStandardInputByteCountReadOffset                                                = 24
	CxAbiCommandStructStandardInputReadBytesToCommandStructOutputStandardInputBytesReadOffset                                                    = 32
	CxAbiCommandStructTypeCodeLlmContextCreate                                                                        CxAbiCommandStructTypeCode = 0x0101
	CxAbiCommandStructLlmContextCreateInputLlmContextTokenCountOffset                                                                            = 16
	CxAbiCommandStructLlmContextCreateOutputLlmContextGidOffset                                                                                  = 24
	CxAbiCommandStructLlmContextCreateOutputLlmContextFirstTokenOffsetFromTokenMemoryStartOffset                                                 = 32
	CxAbiCommandStructTypeCodeLlmContextRemove                                                                        CxAbiCommandStructTypeCode = 0x0102
	CxAbiCommandStructLlmContextRemoveInputLlmContextGidOffset                                                                                   = 16
	CxAbiCommandStructTypeCodeLlmDecodeQueueAddLlmContext                                                             CxAbiCommandStructTypeCode = 0x0111
	CxAbiCommandStructLlmDecodeQueueAddLlmContextInputLlmContextGidOffset                                                                        = 16
	CxAbiCommandStructLlmDecodeQueueAddLlmContextOutputLlmDecodeGidOffset                                                                        = 24
	CxAbiCommandStructTypeCodeLlmDecodeReadDecodedTokens                                                              CxAbiCommandStructTypeCode = 0x0112
	CxAbiCommandStructLlmDecodeReadDecodedTokensInputLlmDecodeGidOffset                                                                          = 16
	CxAbiCommandStructLlmDecodeReadDecodedTokensOutputLlmDecodedTokenCountOffset                                                                 = 24
	CxAbiCommandStructLlmDecodeReadDecodedTokensOutputLlmDecodedFirstTokenOffsetFromTokenMemoryStartOffset                                       = 32
	CxAbiCommandStructTypeCodeLlmDecodeQueueRemoveLlmDecode                                                           CxAbiCommandStructTypeCode = 0x0113
	CxAbiCommandStructLlmDecodeQueueRemoveLlmDecodeInputLlmDecodeGidOffset                                                                       = 16
)

// CxAbiCommandStructFixedSizeBytesTable is the size in bytes of each command by its number, without
// the bytes of a variable one. Read only.
var CxAbiCommandStructFixedSizeBytesTable = [...]int{
	1:   48,
	2:   32,
	3:   24,
	4:   40,
	5:   24,
	6:   24,
	7:   40,
	8:   40,
	9:   32,
	10:  32,
	11:  32,
	12:  32,
	13:  24,
	14:  64,
	15:  64,
	16:  32,
	17:  24,
	18:  24,
	19:  64,
	26:  24,
	27:  24,
	41:  24,
	42:  24,
	43:  24,
	44:  32,
	45:  24,
	46:  56,
	47:  48,
	48:  48,
	49:  48,
	50:  32,
	257: 40,
	258: 24,
	273: 32,
	274: 40,
	275: 24,
}

// CxAbiCommandStructInputFieldCountTable is the count of input fields of each command by its
// number. Read only.
var CxAbiCommandStructInputFieldCountTable = [...]int{
	1:   2,
	2:   1,
	3:   1,
	4:   1,
	5:   1,
	6:   1,
	7:   3,
	8:   3,
	9:   1,
	10:  1,
	11:  1,
	12:  1,
	13:  1,
	14:  5,
	15:  5,
	16:  1,
	17:  1,
	18:  1,
	19:  4,
	26:  0,
	27:  0,
	41:  0,
	42:  1,
	43:  1,
	44:  1,
	45:  1,
	46:  3,
	47:  3,
	48:  3,
	49:  3,
	50:  1,
	257: 1,
	258: 1,
	273: 1,
	274: 1,
	275: 1,
}
