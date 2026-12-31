package ir

import cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"

// opcodeHostAbiCommandTypes is the command of each host ABI opcode. Read only.
var opcodeHostAbiCommandTypes = [...]cxabi.CxAbiCommandStructTypeCode{
	OpcodeHostAbiCommandStructTestCalculateI64SumAndProduct - OpcodeHostAbiFirst:  cxabi.CxAbiCommandStructTypeCodeCommandStructTestCalculateI64SumAndProduct,
	OpcodeHostAbiStringCreate - OpcodeHostAbiFirst:                                cxabi.CxAbiCommandStructTypeCodeStringCreate,
	OpcodeHostAbiStringRemoveReference - OpcodeHostAbiFirst:                       cxabi.CxAbiCommandStructTypeCodeStringRemoveReference,
	OpcodeHostAbiByteBufferCreate - OpcodeHostAbiFirst:                            cxabi.CxAbiCommandStructTypeCodeByteBufferCreate,
	OpcodeHostAbiByteBufferAddReference - OpcodeHostAbiFirst:                      cxabi.CxAbiCommandStructTypeCodeByteBufferAddReference,
	OpcodeHostAbiByteBufferRemoveReference - OpcodeHostAbiFirst:                   cxabi.CxAbiCommandStructTypeCodeByteBufferRemoveReference,
	OpcodeHostAbiByteBufferWriteBytesFromCommandStruct - OpcodeHostAbiFirst:       cxabi.CxAbiCommandStructTypeCodeByteBufferWriteBytesFromCommandStruct,
	OpcodeHostAbiByteBufferReadBytesToCommandStruct - OpcodeHostAbiFirst:          cxabi.CxAbiCommandStructTypeCodeByteBufferReadBytesToCommandStruct,
	OpcodeHostAbiOsFileOpenWithReadAccess - OpcodeHostAbiFirst:                    cxabi.CxAbiCommandStructTypeCodeOsFileOpenWithReadAccess,
	OpcodeHostAbiOsFileOpenWithWriteAccess - OpcodeHostAbiFirst:                   cxabi.CxAbiCommandStructTypeCodeOsFileOpenWithWriteAccess,
	OpcodeHostAbiOsFileOpenWithAppendAccess - OpcodeHostAbiFirst:                  cxabi.CxAbiCommandStructTypeCodeOsFileOpenWithAppendAccess,
	OpcodeHostAbiOsFileCreate - OpcodeHostAbiFirst:                                cxabi.CxAbiCommandStructTypeCodeOsFileCreate,
	OpcodeHostAbiOsFileDescriptorClose - OpcodeHostAbiFirst:                       cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorClose,
	OpcodeHostAbiOsFileDescriptorReadBytesToByteBuffer - OpcodeHostAbiFirst:       cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorReadBytesToByteBuffer,
	OpcodeHostAbiOsFileDescriptorWriteBytesFromByteBuffer - OpcodeHostAbiFirst:    cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorWriteBytesFromByteBuffer,
	OpcodeHostAbiOsFileDescriptorReadFileByteCount - OpcodeHostAbiFirst:           cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorReadFileByteCount,
	OpcodeHostAbiOsFileRemove - OpcodeHostAbiFirst:                                cxabi.CxAbiCommandStructTypeCodeOsFileRemove,
	OpcodeHostAbiClockMonotonicReadNanoseconds - OpcodeHostAbiFirst:               cxabi.CxAbiCommandStructTypeCodeClockMonotonicReadNanoseconds,
	OpcodeHostAbiRandomNumberGenerateI64 - OpcodeHostAbiFirst:                     cxabi.CxAbiCommandStructTypeCodeRandomNumberGenerateI64,
	OpcodeHostAbiClockWallReadNanoseconds - OpcodeHostAbiFirst:                    cxabi.CxAbiCommandStructTypeCodeClockWallReadNanoseconds,
	OpcodeHostAbiClockMonotonicWaitNanoseconds - OpcodeHostAbiFirst:               cxabi.CxAbiCommandStructTypeCodeClockMonotonicWaitNanoseconds,
	OpcodeHostAbiLlmContextCreate - OpcodeHostAbiFirst:                            cxabi.CxAbiCommandStructTypeCodeLlmContextCreate,
	OpcodeHostAbiLlmContextRemove - OpcodeHostAbiFirst:                            cxabi.CxAbiCommandStructTypeCodeLlmContextRemove,
	OpcodeHostAbiLlmDecodeQueueAddLlmContext - OpcodeHostAbiFirst:                 cxabi.CxAbiCommandStructTypeCodeLlmDecodeQueueAddLlmContext,
	OpcodeHostAbiLlmDecodeReadDecodedTokens - OpcodeHostAbiFirst:                  cxabi.CxAbiCommandStructTypeCodeLlmDecodeReadDecodedTokens,
	OpcodeHostAbiLlmDecodeQueueRemoveLlmDecode - OpcodeHostAbiFirst:               cxabi.CxAbiCommandStructTypeCodeLlmDecodeQueueRemoveLlmDecode,
	OpcodeHostAbiOsDirectoryTreeCreate - OpcodeHostAbiFirst:                       cxabi.CxAbiCommandStructTypeCodeOsDirectoryTreeCreate,
	OpcodeHostAbiOsDirectoryReadEntryNamesToByteBuffer - OpcodeHostAbiFirst:       cxabi.CxAbiCommandStructTypeCodeOsDirectoryReadEntryNamesToByteBuffer,
	OpcodeHostAbiOsFileDescriptorSyncWrittenBytesToDisk - OpcodeHostAbiFirst:      cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorSyncWrittenBytesToDisk,
	OpcodeHostAbiOsFileOpenWithReadWriteAccess - OpcodeHostAbiFirst:               cxabi.CxAbiCommandStructTypeCodeOsFileOpenWithReadWriteAccess,
	OpcodeHostAbiOsDirectoryTreeRemove - OpcodeHostAbiFirst:                       cxabi.CxAbiCommandStructTypeCodeOsDirectoryTreeRemove,
	OpcodeHostAbiOsWorkingDirectoryReadPathToByteBuffer - OpcodeHostAbiFirst:      cxabi.CxAbiCommandStructTypeCodeOsWorkingDirectoryReadPathToByteBuffer,
	OpcodeHostAbiOsFileDescriptorWriteBytesFromCommandStruct - OpcodeHostAbiFirst: cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorWriteBytesFromCommandStruct,
	OpcodeHostAbiOsFileDescriptorReadBytesToCommandStruct - OpcodeHostAbiFirst:    cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorReadBytesToCommandStruct,
	OpcodeHostAbiStandardInputReadBytesToByteBuffer - OpcodeHostAbiFirst:          cxabi.CxAbiCommandStructTypeCodeStandardInputReadBytesToByteBuffer,
	OpcodeHostAbiStandardInputReadBytesToCommandStruct - OpcodeHostAbiFirst:       cxabi.CxAbiCommandStructTypeCodeStandardInputReadBytesToCommandStruct,
}

// OpcodeHostAbiCommandType returns the command of op, for which OpcodeHostAbi
// is true.
func OpcodeCxAbiCommandStructTypeCodeFindFof(op CxIrOpcode) cxabi.CxAbiCommandStructTypeCode {
	return opcodeHostAbiCommandTypes[op-OpcodeHostAbiFirst]
}

// imageCheckHostAbiOperands checks operands, the CxIrInstructionN instructions after a fixed
// size command: an OpcodeCallArg for each input of its struct in order, then an
// OpcodeCallResult for each output or error the program takes.
func imageCheckHostAbiOperands(op CxIrOpcode, operands []CxIrInstruction) bool {
	index := OpcodeCxAbiCommandStructTypeCodeFindFof(op).CxAbiCommandStructTypeCodeTableIndexReadFof()
	inputCount := cxabi.CxAbiCommandStructInputFieldCountTable[index]
	outputsStart := uint32(cxabi.CxAbiCommandStructHeaderSizeBytes + cxabi.CxAbiCommandStructFieldSizeBytes*inputCount)
	if len(operands) < inputCount {
		return false
	}
	for i := range operands {
		in := &operands[i]
		if in.CxIrInstructionN != cxabi.CxAbiCommandStructFieldSizeBytes {
			return false
		}
		if i < inputCount {
			if in.CxIrInstructionOpcode != OpcodeCallArg || in.CxIrInstructionC != uint32(cxabi.CxAbiCommandStructHeaderSizeBytes+cxabi.CxAbiCommandStructFieldSizeBytes*i) {
				return false
			}
			continue
		}
		output := in.CxIrInstructionA >= outputsStart && in.CxIrInstructionA < uint32(cxabi.CxAbiCommandStructFixedSizeBytesTable[index]) && in.CxIrInstructionA%cxabi.CxAbiCommandStructFieldSizeBytes == 0
		if in.CxIrInstructionOpcode != OpcodeCallResult || !output && in.CxIrInstructionA != cxabi.CxAbiCommandStructHeaderOutputErrorCodeOffset {
			return false
		}
	}
	return true
}

// OpcodeHostAbiFileCheckFof reports whether op is a command of the library file.
func OpcodeHostAbiFileCheckFof(op CxIrOpcode) bool {
	return op >= OpcodeHostAbiOsFileOpenWithReadAccess && op <= OpcodeHostAbiOsFileRemove || op >= OpcodeHostAbiOsDirectoryTreeCreate && op <= OpcodeHostAbiOsFileDescriptorReadBytesToCommandStruct
}

// OpcodeHostAbiStandardInputCheckFof reports whether op is a command that waits for input.
func OpcodeHostAbiStandardInputCheckFof(op CxIrOpcode) bool {
	return op == OpcodeHostAbiStandardInputReadBytesToByteBuffer || op == OpcodeHostAbiStandardInputReadBytesToCommandStruct
}
