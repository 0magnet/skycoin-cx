//go:build !nocxos && (!cxcore || cxcorelibraryfile)

// VIOLATION HOST-093: H, the machine holds the open files and the file log. It moves to a host package.

package vm

import (
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"
	fileprovider "github.com/skycoin/skycoin-cx/t1-cx-runtime-file-command-executor"
)

// CxIrVirtualMachineFileState is the open files and the file log of one program run.
type CxIrVirtualMachineFileState = fileprovider.HostCommandFileExecutorState

// machineFileLog returns the file log of the program, nil without one.
func (machine *CxIrVirtualMachine) machineFileLog() *sandbox.FileAccessLog {
	if machine.CxIrVirtualMachineFiles == nil {
		return nil
	}
	return &machine.CxIrVirtualMachineFiles.HostCommandFileExecutorStateLog
}

// machineFilesSet gives machine, which runs an image of a program, the open
// files and the file log of that program. Its provider keeps no backing, so
// the image reaches the open handles and no path.
func (machine *CxIrVirtualMachine) machineFilesSet(files *CxIrVirtualMachineFileState) {
	machine.CxIrVirtualMachineFiles = files
	if provider, found := machine.CxIrVirtualMachineHostProvider.(*fileprovider.HostCommandFileExecutor); found {
		provider.HostCommandFileExecutorFiles = files
	}
}
