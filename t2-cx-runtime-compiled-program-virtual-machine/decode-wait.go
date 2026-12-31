package vm

import (
	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	runstate "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-state-outside-memory"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
)

// decodeTokensReadRun runs llm-decode_read-decoded-tokens with operands, its gid first. Without
// an output it stops before the command, which then runs after Resume.
func (machine *CxIrVirtualMachine) decodeTokensReadRun(reference *cxabi.CxAbiCxIrRunHostReference, operands []ir.CxIrInstruction) CxIrRunStopCode {
	decodeGidOperand := &operands[0]
	decodeGid := rI64(machine.CxIrVirtualMachineMemory, decodeGidOperand.CxIrInstructionA+machine.CxIrVirtualMachineFramePointer&-uint32(decodeGidOperand.CxIrInstructionMode&ir.CxIrInstructionModeFrameA))
	if reference.CxAbiCxIrRunHostReferenceLlmDecodeOutputMissingCheckFon(decodeGid) {
		machine.cxIrVirtualMachineResumeProgramCounter = machine.CxIrVirtualMachineProgramCounter
		machine.cxIrVirtualMachineDecodeWaiting = true
		return CxIrRunStopCodeLlmDecodeWait
	}
	machine.cxIrVirtualMachineResumeProgramCounter += uint32(len(operands))
	command, _ := reference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateCommandStructReserveFon(cxabi.CxAbiCommandStructTypeCodeLlmDecodeReadDecodedTokens, 0)
	stop := machine.hostAbiCommandOperandsRun(reference, command, operands)
	if stop != stopSlow {
		return stop
	}
	switch command.CxAbiCommandStructErrorCodeReadFof() {
	case cxabi.CxAbiCommandStructErrorCodeLlmDecodeContextTooLong:
		return machine.slowStop(CxIrRunStopCodeLlmDecodeContextTooLong)
	case cxabi.CxAbiCommandStructErrorCodeLlmDecodeRequestInvalid:
		return machine.slowStop(CxIrRunStopCodeLlmDecodeRequestInvalid)
	}
	return stopSlow
}

// decodeWaitFinish waits for the output after CxIrRunStopCodeLlmDecodeWait. It returns false when
// the host stopped the run.
func (machine *CxIrVirtualMachine) decodeWaitFinish() bool {
	machine.cxIrVirtualMachineDecodeWaiting = false
	machine.CxIrVirtualMachineRunState.CxRunStateCodeSet(runstate.CxRunStateCodeDecodeAnswerWait)
	machine.CxIrVirtualMachineCxAbiCxIrRunHostReference.CxAbiCxIrRunHostReferenceLlmDecodeOutputWaitFon()
	return !machine.CxIrVirtualMachineStopRequested.Load()
}
