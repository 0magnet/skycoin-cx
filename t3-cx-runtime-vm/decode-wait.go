package vm

import (
	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
	"github.com/skycoin/skycoin-cx/t2-cx-core-runstate"
	"github.com/skycoin/skycoin-cx/t2-cx-runtime-ir"
)

// decodeTokensReadRun runs decode_tokens-read with operands, its gid first. Without
// an answer it stops before the command, which then runs after Resume.
func (machine *Machine) decodeTokensReadRun(state *hostabi.ProgramState, operands []ir.Instr) Stop {
	decodeGidOperand := &operands[0]
	decodeGid := rI64(machine.MachineMemory, decodeGidOperand.InstrA+machine.MachineFramePointer&-uint32(decodeGidOperand.InstrMode&ir.InstrModeFrameA))
	if state.ProgramStateDecodeWaiting(decodeGid) {
		machine.machineResumePc = machine.MachinePc
		machine.machineDecodeWaiting = true
		return StopDecodeWait
	}
	machine.machineResumePc += uint32(len(operands))
	command, _ := state.ProgramStateCommandTake(hostabi.CommandTypeLlmAsynchronousDecodeTokensRead, 0)
	stop := machine.hostAbiCommandOperandsRun(state, command, operands)
	if stop != stopSlow {
		return stop
	}
	switch command.CommandErrorOf() {
	case hostabi.CommandErrorDecodeContextTooLong:
		return machine.slowStop(StopDecodeContextTooLong)
	case hostabi.CommandErrorDecodeRequestInvalid:
		return machine.slowStop(StopDecodeRequestInvalid)
	}
	return stopSlow
}

// decodeWaitFinish waits for the answer after StopDecodeWait. It returns false when
// the host stopped the run.
func (machine *Machine) decodeWaitFinish() bool {
	machine.machineDecodeWaiting = false
	machine.MachineRunState.CxRunStateCodeSet(runstate.CxRunStateCodeDecodeAnswerWait)
	machine.MachineHostAbi.ProgramStateDecodeWaitRun()
	return !machine.MachineStopRequested.Load()
}
