package vm

import (
	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
	"github.com/skycoin/skycoin-cx/t2-cx-core-runstate"
	"github.com/skycoin/skycoin-cx/t2-cx-runtime-ir"
)

// decodeTokensReadRun runs llm-decode_read-decoded-tokens with operands, its gid first. Without
// an output it stops before the command, which then runs after Resume.
func (machine *Machine) decodeTokensReadRun(reference *cxabi.CxAbiProgramRunHostReference, operands []ir.Instr) Stop {
	decodeGidOperand := &operands[0]
	decodeGid := rI64(machine.MachineMemory, decodeGidOperand.InstrA+machine.MachineFramePointer&-uint32(decodeGidOperand.InstrMode&ir.InstrModeFrameA))
	if reference.CxAbiProgramRunHostReferenceLlmDecodeOutputMissingCheckFon(decodeGid) {
		machine.machineResumePc = machine.MachinePc
		machine.machineDecodeWaiting = true
		return StopDecodeWait
	}
	machine.machineResumePc += uint32(len(operands))
	command, _ := reference.CxAbiProgramRunHostReferenceState.CxAbiProgramRunStateCommandStructReserveFon(cxabi.CxAbiCommandStructTypeCodeLlmDecodeReadDecodedTokens, 0)
	stop := machine.hostAbiCommandOperandsRun(reference, command, operands)
	if stop != stopSlow {
		return stop
	}
	switch command.CxAbiCommandStructErrorCodeReadFof() {
	case cxabi.CxAbiCommandStructErrorCodeLlmDecodeContextTooLong:
		return machine.slowStop(StopDecodeContextTooLong)
	case cxabi.CxAbiCommandStructErrorCodeLlmDecodeRequestInvalid:
		return machine.slowStop(StopDecodeRequestInvalid)
	}
	return stopSlow
}

// decodeWaitFinish waits for the output after StopDecodeWait. It returns false when
// the host stopped the run.
func (machine *Machine) decodeWaitFinish() bool {
	machine.machineDecodeWaiting = false
	machine.MachineRunState.CxRunStateCodeSet(runstate.CxRunStateCodeDecodeAnswerWait)
	machine.MachineCxAbiProgramRunHostReference.CxAbiProgramRunHostReferenceLlmDecodeOutputWaitFon()
	return !machine.MachineStopRequested.Load()
}
