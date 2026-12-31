// VIOLATION HOST-098: S, the executor calls the terminal of the host itself. It needs the new command
// cx-host-abi.terminal_bytes-write.

package vm

import (
	terminal "github.com/skycoin/skycoin-cx/t0-cx-runtime-program-terminal"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
)

// terminalOpcodeRun runs the terminal opcode op of terminalState on the block at offset,
// decision D142. A buffer is the address and size the lowering wrote, empty
// when it lies outside memory.
func terminalOpcodeRun(terminalState *terminal.CxIrRunTerminalState, op ir.CxIrOpcode, memory []byte, offset uint32) {
	switch op {
	case ir.OpcodeTerminalArgCount:
		valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(offset), terminalState.ArgCount())
	case ir.OpcodeTerminalArgRead:
		buffer := terminalBuffer(memory, offset+4)
		valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(offset+4+2*machinePointerSizeBytes), terminalState.ArgRead(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(offset)), buffer))
	case ir.OpcodeTerminalInputLineRead:
		buffer := terminalBuffer(memory, offset)
		valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(offset+2*machinePointerSizeBytes), terminalState.InputLineRead(buffer))
	}
}

// terminalBuffer returns the ui8 array whose address and size are at offset.
func terminalBuffer(memory []byte, offset uint32) []byte {
	address := uint64(valuetypes.PtrRead(memory, valuetypes.CxMemoryAddress(offset)))
	bufferSizeBytes := uint64(valuetypes.PtrRead(memory, valuetypes.CxMemoryAddress(offset+machinePointerSizeBytes)))
	if address+bufferSizeBytes > uint64(len(memory)) {
		return nil
	}
	return memory[address : address+bufferSizeBytes]
}
