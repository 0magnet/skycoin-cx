package ir

import cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"

// opcodeHostAbiCommandTypes is the command of each host ABI opcode. Read only.
var opcodeHostAbiCommandTypes = [...]cxabi.CxAbiCommandStructTypeCode{
	OpcodeHostAbiTestSumProduct - OpcodeHostAbiFirst:                          cxabi.CxAbiCommandStructTypeCodeTestSumProduct,
	OpcodeHostAbiStringCreate - OpcodeHostAbiFirst:                            cxabi.CxAbiCommandStructTypeCodeStringCreate,
	OpcodeHostAbiStringReferenceRemove - OpcodeHostAbiFirst:                   cxabi.CxAbiCommandStructTypeCodeStringReferenceRemove,
	OpcodeHostAbiBufferCreate - OpcodeHostAbiFirst:                            cxabi.CxAbiCommandStructTypeCodeBufferCreate,
	OpcodeHostAbiBufferReferenceAdd - OpcodeHostAbiFirst:                      cxabi.CxAbiCommandStructTypeCodeBufferReferenceAdd,
	OpcodeHostAbiBufferReferenceRemove - OpcodeHostAbiFirst:                   cxabi.CxAbiCommandStructTypeCodeBufferReferenceRemove,
	OpcodeHostAbiBufferBytesWrite - OpcodeHostAbiFirst:                        cxabi.CxAbiCommandStructTypeCodeBufferBytesWrite,
	OpcodeHostAbiBufferBytesRead - OpcodeHostAbiFirst:                         cxabi.CxAbiCommandStructTypeCodeBufferBytesRead,
	OpcodeHostAbiFileOpenRead - OpcodeHostAbiFirst:                            cxabi.CxAbiCommandStructTypeCodeFileOpenRead,
	OpcodeHostAbiFileOpenWrite - OpcodeHostAbiFirst:                           cxabi.CxAbiCommandStructTypeCodeFileOpenWrite,
	OpcodeHostAbiFileOpenAppend - OpcodeHostAbiFirst:                          cxabi.CxAbiCommandStructTypeCodeFileOpenAppend,
	OpcodeHostAbiFileCreate - OpcodeHostAbiFirst:                              cxabi.CxAbiCommandStructTypeCodeFileCreate,
	OpcodeHostAbiFileClose - OpcodeHostAbiFirst:                               cxabi.CxAbiCommandStructTypeCodeFileClose,
	OpcodeHostAbiFileBytesRead - OpcodeHostAbiFirst:                           cxabi.CxAbiCommandStructTypeCodeFileBytesRead,
	OpcodeHostAbiFileBytesWrite - OpcodeHostAbiFirst:                          cxabi.CxAbiCommandStructTypeCodeFileBytesWrite,
	OpcodeHostAbiFileSizeRead - OpcodeHostAbiFirst:                            cxabi.CxAbiCommandStructTypeCodeFileSizeRead,
	OpcodeHostAbiFileRemove - OpcodeHostAbiFirst:                              cxabi.CxAbiCommandStructTypeCodeFileRemove,
	OpcodeHostAbiClockMonotonicNanosecondsRead - OpcodeHostAbiFirst:           cxabi.CxAbiCommandStructTypeCodeClockMonotonicNanosecondsRead,
	OpcodeHostAbiRandomI64Generate - OpcodeHostAbiFirst:                       cxabi.CxAbiCommandStructTypeCodeRandomI64Generate,
	OpcodeHostAbiClockWallNanosecondsRead - OpcodeHostAbiFirst:                cxabi.CxAbiCommandStructTypeCodeClockWallNanosecondsRead,
	OpcodeHostAbiClockMonotonicNanosecondsWait - OpcodeHostAbiFirst:           cxabi.CxAbiCommandStructTypeCodeClockMonotonicNanosecondsWait,
	OpcodeHostAbiLlmContextContextCreate - OpcodeHostAbiFirst:                 cxabi.CxAbiCommandStructTypeCodeLlmContextContextCreate,
	OpcodeHostAbiLlmContextContextRemove - OpcodeHostAbiFirst:                 cxabi.CxAbiCommandStructTypeCodeLlmContextContextRemove,
	OpcodeHostAbiLlmAsynchronousDecodeQueueContextAdd - OpcodeHostAbiFirst:    cxabi.CxAbiCommandStructTypeCodeLlmAsynchronousDecodeQueueContextAdd,
	OpcodeHostAbiLlmAsynchronousDecodeTokensRead - OpcodeHostAbiFirst:         cxabi.CxAbiCommandStructTypeCodeLlmAsynchronousDecodeTokensRead,
	OpcodeHostAbiLlmAsynchronousDecodeQueueContextRemove - OpcodeHostAbiFirst: cxabi.CxAbiCommandStructTypeCodeLlmAsynchronousDecodeQueueContextRemove,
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
