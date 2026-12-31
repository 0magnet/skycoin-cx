//go:build cxcore && !cxcorelibrarynet

package vm

import (
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
)

// netOpcodeRun does nothing in a core built without cxcorelibrarynet. The
// core refuses a program that uses the net library before it runs, so no
// net opcode reaches the vm (decision D119).
func netOpcodeRun(netState *CxIrVirtualMachineNetState, op ir.CxIrOpcode, memory []byte, offset uint32) bool {
	return true
}
