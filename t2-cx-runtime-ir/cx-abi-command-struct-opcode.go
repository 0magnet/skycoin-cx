package ir

import cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"

// opcodeHostAbiCommandTypes is the command of each host ABI opcode. Read only.
var opcodeHostAbiCommandTypes = [...]cxabi.CxAbiCommandStructTypeCode{
	OpcodeHostAbiCommandStructTestCalculateI64SumAndProduct - OpcodeHostAbiFirst: cxabi.CxAbiCommandStructTypeCodeCommandStructTestCalculateI64SumAndProduct,
	OpcodeHostAbiStringCreate - OpcodeHostAbiFirst:                               cxabi.CxAbiCommandStructTypeCodeStringCreate,
	OpcodeHostAbiStringRemoveReference - OpcodeHostAbiFirst:                      cxabi.CxAbiCommandStructTypeCodeStringRemoveReference,
	OpcodeHostAbiByteBufferCreate - OpcodeHostAbiFirst:                           cxabi.CxAbiCommandStructTypeCodeByteBufferCreate,
	OpcodeHostAbiByteBufferAddReference - OpcodeHostAbiFirst:                     cxabi.CxAbiCommandStructTypeCodeByteBufferAddReference,
	OpcodeHostAbiByteBufferRemoveReference - OpcodeHostAbiFirst:                  cxabi.CxAbiCommandStructTypeCodeByteBufferRemoveReference,
	OpcodeHostAbiByteBufferWriteBytesFromCommandStruct - OpcodeHostAbiFirst:      cxabi.CxAbiCommandStructTypeCodeByteBufferWriteBytesFromCommandStruct,
	OpcodeHostAbiByteBufferReadBytesToCommandStruct - OpcodeHostAbiFirst:         cxabi.CxAbiCommandStructTypeCodeByteBufferReadBytesToCommandStruct,
	OpcodeHostAbiOsFileOpenWithReadAccess - OpcodeHostAbiFirst:                   cxabi.CxAbiCommandStructTypeCodeOsFileOpenWithReadAccess,
	OpcodeHostAbiOsFileOpenWithWriteAccess - OpcodeHostAbiFirst:                  cxabi.CxAbiCommandStructTypeCodeOsFileOpenWithWriteAccess,
	OpcodeHostAbiOsFileOpenWithAppendAccess - OpcodeHostAbiFirst:                 cxabi.CxAbiCommandStructTypeCodeOsFileOpenWithAppendAccess,
	OpcodeHostAbiOsFileCreate - OpcodeHostAbiFirst:                               cxabi.CxAbiCommandStructTypeCodeOsFileCreate,
	OpcodeHostAbiOsFileDescriptorClose - OpcodeHostAbiFirst:                      cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorClose,
	OpcodeHostAbiOsFileDescriptorReadBytesToByteBuffer - OpcodeHostAbiFirst:      cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorReadBytesToByteBuffer,
	OpcodeHostAbiOsFileDescriptorWriteBytesFromByteBuffer - OpcodeHostAbiFirst:   cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorWriteBytesFromByteBuffer,
	OpcodeHostAbiOsFileDescriptorReadFileByteCount - OpcodeHostAbiFirst:          cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorReadFileByteCount,
	OpcodeHostAbiOsFileRemove - OpcodeHostAbiFirst:                               cxabi.CxAbiCommandStructTypeCodeOsFileRemove,
	OpcodeHostAbiClockMonotonicReadNanoseconds - OpcodeHostAbiFirst:              cxabi.CxAbiCommandStructTypeCodeClockMonotonicReadNanoseconds,
	OpcodeHostAbiRandomNumberGenerateI64 - OpcodeHostAbiFirst:                    cxabi.CxAbiCommandStructTypeCodeRandomNumberGenerateI64,
	OpcodeHostAbiClockWallReadNanoseconds - OpcodeHostAbiFirst:                   cxabi.CxAbiCommandStructTypeCodeClockWallReadNanoseconds,
	OpcodeHostAbiClockMonotonicWaitNanoseconds - OpcodeHostAbiFirst:              cxabi.CxAbiCommandStructTypeCodeClockMonotonicWaitNanoseconds,
	OpcodeHostAbiLlmContextCreate - OpcodeHostAbiFirst:                           cxabi.CxAbiCommandStructTypeCodeLlmContextCreate,
	OpcodeHostAbiLlmContextRemove - OpcodeHostAbiFirst:                           cxabi.CxAbiCommandStructTypeCodeLlmContextRemove,
	OpcodeHostAbiLlmDecodeQueueAddLlmContext - OpcodeHostAbiFirst:                cxabi.CxAbiCommandStructTypeCodeLlmDecodeQueueAddLlmContext,
	OpcodeHostAbiLlmDecodeReadDecodedTokens - OpcodeHostAbiFirst:                 cxabi.CxAbiCommandStructTypeCodeLlmDecodeReadDecodedTokens,
	OpcodeHostAbiLlmDecodeQueueRemoveLlmDecode - OpcodeHostAbiFirst:              cxabi.CxAbiCommandStructTypeCodeLlmDecodeQueueRemoveLlmDecode,
}

// OpcodeHostAbiCommandType returns the command of op, for which OpcodeHostAbi
// is true.
func OpcodeCxAbiCommandStructTypeCodeFindFof(op Opcode) cxabi.CxAbiCommandStructTypeCode {
	return opcodeHostAbiCommandTypes[op-OpcodeHostAbiFirst]
}

// imageCheckHostAbiOperands checks operands, the InstrN instructions after a fixed
// size command: an OpcodeCallArg for each input of its struct in order, then an
// OpcodeCallResult for each output or error the program takes.
func imageCheckHostAbiOperands(op Opcode, operands []Instr) bool {
	index := OpcodeCxAbiCommandStructTypeCodeFindFof(op).CxAbiCommandStructTypeCodeTableIndexReadFof()
	inputCount := cxabi.CxAbiCommandStructInputFieldCountTable[index]
	outputsStart := uint32(cxabi.CxAbiCommandStructHeaderSizeBytes + cxabi.CxAbiCommandStructFieldSizeBytes*inputCount)
	if len(operands) < inputCount {
		return false
	}
	for i := range operands {
		in := &operands[i]
		if in.InstrN != cxabi.CxAbiCommandStructFieldSizeBytes {
			return false
		}
		if i < inputCount {
			if in.InstrOpcode != OpcodeCallArg || in.InstrC != uint32(cxabi.CxAbiCommandStructHeaderSizeBytes+cxabi.CxAbiCommandStructFieldSizeBytes*i) {
				return false
			}
			continue
		}
		output := in.InstrA >= outputsStart && in.InstrA < uint32(cxabi.CxAbiCommandStructFixedSizeBytesTable[index]) && in.InstrA%cxabi.CxAbiCommandStructFieldSizeBytes == 0
		if in.InstrOpcode != OpcodeCallResult || !output && in.InstrA != cxabi.CxAbiCommandStructHeaderOutputErrorCodeOffset {
			return false
		}
	}
	return true
}
