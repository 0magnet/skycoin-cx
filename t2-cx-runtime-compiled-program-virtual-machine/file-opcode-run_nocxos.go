//go:build nocxos || (cxcore && !cxcorelibraryfile)

// VIOLATION HOST-091: H, the executor names the old command layer. It moves to a host package.

package vm

import (
	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-runtime-commands-program-sends-to-host"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
)

// machineHostProviderDefault gives no provider in a build without the file
// library.
func machineHostProviderDefault() hostcommand.HostCommandExecutor {
	return nil
}

// fileOpcodeRun does nothing in a build without the file library, which
// refuses a program that uses it before it runs (decision D119).
func (machine *CxIrVirtualMachine) fileOpcodeRun(op ir.CxIrOpcode, memory []byte, offset uint32) CxIrRunStopCode {
	return stopSlow
}

// fileLogOutputFlushNeeded is false in a build without a file log.
func (machine *CxIrVirtualMachine) fileLogOutputFlushNeeded() bool {
	return false
}
