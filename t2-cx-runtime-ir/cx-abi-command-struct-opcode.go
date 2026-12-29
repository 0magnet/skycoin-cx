package ir

import cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"

// opcodeHostAbiCommandTypes is the command of each host ABI opcode. Read only.
var opcodeHostAbiCommandTypes = [...]cxabi.CxAbiCommandStructTypeCode{
	OpcodeHostAbiTestSumProductCalculate - OpcodeHostAbiFirst:                 cxabi.CxAbiCommandStructTypeCodeTestSumProductCalculate,
	OpcodeHostAbiStringCreate - OpcodeHostAbiFirst:                            cxabi.CxAbiCommandStructTypeCodeStringCreate,
	OpcodeHostAbiStringReferenceRemove - OpcodeHostAbiFirst:                   cxabi.CxAbiCommandStructTypeCodeStringReferenceRemove,
	OpcodeHostAbiByteBufferCreate - OpcodeHostAbiFirst:                        cxabi.CxAbiCommandStructTypeCodeByteBufferCreate,
	OpcodeHostAbiByteBufferReferenceAdd - OpcodeHostAbiFirst:                  cxabi.CxAbiCommandStructTypeCodeByteBufferReferenceAdd,
	OpcodeHostAbiByteBufferReferenceRemove - OpcodeHostAbiFirst:               cxabi.CxAbiCommandStructTypeCodeByteBufferReferenceRemove,
	OpcodeHostAbiByteBufferBytesWrite - OpcodeHostAbiFirst:                    cxabi.CxAbiCommandStructTypeCodeByteBufferBytesWrite,
	OpcodeHostAbiByteBufferBytesRead - OpcodeHostAbiFirst:                     cxabi.CxAbiCommandStructTypeCodeByteBufferBytesRead,
	OpcodeHostAbiFileReadAccessOpen - OpcodeHostAbiFirst:                      cxabi.CxAbiCommandStructTypeCodeFileReadAccessOpen,
	OpcodeHostAbiFileWriteAccessOpen - OpcodeHostAbiFirst:                     cxabi.CxAbiCommandStructTypeCodeFileWriteAccessOpen,
	OpcodeHostAbiFileAppendAccessOpen - OpcodeHostAbiFirst:                    cxabi.CxAbiCommandStructTypeCodeFileAppendAccessOpen,
	OpcodeHostAbiFileCreate - OpcodeHostAbiFirst:                              cxabi.CxAbiCommandStructTypeCodeFileCreate,
	OpcodeHostAbiFileClose - OpcodeHostAbiFirst:                               cxabi.CxAbiCommandStructTypeCodeFileClose,
	OpcodeHostAbiFileBytesRead - OpcodeHostAbiFirst:                           cxabi.CxAbiCommandStructTypeCodeFileBytesRead,
	OpcodeHostAbiFileBytesWrite - OpcodeHostAbiFirst:                          cxabi.CxAbiCommandStructTypeCodeFileBytesWrite,
	OpcodeHostAbiFileByteCountRead - OpcodeHostAbiFirst:                       cxabi.CxAbiCommandStructTypeCodeFileByteCountRead,
	OpcodeHostAbiFileRemove - OpcodeHostAbiFirst:                              cxabi.CxAbiCommandStructTypeCodeFileRemove,
	OpcodeHostAbiClockMonotonicNanosecondsRead - OpcodeHostAbiFirst:           cxabi.CxAbiCommandStructTypeCodeClockMonotonicNanosecondsRead,
	OpcodeHostAbiRandomNumberI64Generate - OpcodeHostAbiFirst:                 cxabi.CxAbiCommandStructTypeCodeRandomNumberI64Generate,
	OpcodeHostAbiClockWallNanosecondsRead - OpcodeHostAbiFirst:                cxabi.CxAbiCommandStructTypeCodeClockWallNanosecondsRead,
	OpcodeHostAbiClockMonotonicNanosecondsWait - OpcodeHostAbiFirst:           cxabi.CxAbiCommandStructTypeCodeClockMonotonicNanosecondsWait,
	OpcodeHostAbiLlmContextContextCreate - OpcodeHostAbiFirst:                 cxabi.CxAbiCommandStructTypeCodeLlmContextContextCreate,
	OpcodeHostAbiLlmContextContextRemove - OpcodeHostAbiFirst:                 cxabi.CxAbiCommandStructTypeCodeLlmContextContextRemove,
	OpcodeHostAbiLlmAsynchronousDecodeQueueContextAdd - OpcodeHostAbiFirst:    cxabi.CxAbiCommandStructTypeCodeLlmAsynchronousDecodeQueueContextAdd,
	OpcodeHostAbiLlmAsynchronousDecodeTokensRead - OpcodeHostAbiFirst:         cxabi.CxAbiCommandStructTypeCodeLlmAsynchronousDecodeTokensRead,
	OpcodeHostAbiLlmAsynchronousDecodeQueueContextRemove - OpcodeHostAbiFirst: cxabi.CxAbiCommandStructTypeCodeLlmAsynchronousDecodeQueueContextRemove,
	OpcodeHostAbiFileDirectoryTreeCreate - OpcodeHostAbiFirst:                 cxabi.CxAbiCommandStructTypeCodeFileDirectoryTreeCreate,
	OpcodeHostAbiFileDirectoryEntriesRead - OpcodeHostAbiFirst:                cxabi.CxAbiCommandStructTypeCodeFileDirectoryEntriesRead,
	OpcodeHostAbiFileBytesSync - OpcodeHostAbiFirst:                           cxabi.CxAbiCommandStructTypeCodeFileBytesSync,
	OpcodeHostAbiFileReadWriteAccessOpen - OpcodeHostAbiFirst:                 cxabi.CxAbiCommandStructTypeCodeFileReadWriteAccessOpen,
	OpcodeHostAbiFileDirectoryTreeRemove - OpcodeHostAbiFirst:                 cxabi.CxAbiCommandStructTypeCodeFileDirectoryTreeRemove,
	OpcodeHostAbiFileDirectoryWorkingPathRead - OpcodeHostAbiFirst:            cxabi.CxAbiCommandStructTypeCodeFileDirectoryWorkingPathRead,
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
		if in.InstrOpcode != OpcodeCallResult || !output && in.InstrA != cxabi.CxAbiCommandStructHeaderErrorCodeOffset {
			return false
		}
	}
	return true
}
