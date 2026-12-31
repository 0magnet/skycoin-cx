package vm

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	runstate "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-state-outside-memory"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
)

// netOpcodeShownRun is netOpcodeRun with the state of the run around it. A
// net.SocketsSendQueuedBytesAndCollectEvents with a time limit waits for the network, and the opcodes that
// only read what it took are short commands.
func (machine *CxIrVirtualMachine) netOpcodeShownRun(op ir.CxIrOpcode, offset uint32) bool {
	code := runstate.CxRunStateCodeHostCommandExecute
	switch op {
	case ir.OpcodeNetUpdate:
		if valuetypes.I32Read(machine.CxIrVirtualMachineMemory, valuetypes.CxMemoryAddress(offset)) != 0 {
			code = runstate.CxRunStateCodeHostAnswerWait
		}
	case ir.OpcodeNetReadyCount, ir.OpcodeNetReadyNext, ir.OpcodeNetClock:
		if !machine.CxIrVirtualMachineRunState.CxRunStateShortCommandsShown() {
			return netOpcodeRun(machine.CxIrVirtualMachineNet, op, machine.CxIrVirtualMachineMemory, offset)
		}
	}
	previous := machine.CxIrVirtualMachineRunState.CxRunStateCodeSet(code)
	ran := netOpcodeRun(machine.CxIrVirtualMachineNet, op, machine.CxIrVirtualMachineMemory, offset)
	machine.CxIrVirtualMachineRunState.CxRunStateCodeSet(previous)
	return ran
}
