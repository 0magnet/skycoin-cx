//go:build nocxos || (cxcore && !cxcorelibraryfile)

package vm

// CxIrVirtualMachineFileState is empty in a build without the file library.
type CxIrVirtualMachineFileState = struct{}

// machineFilesSet does nothing in a build without the file library.
func (machine *CxIrVirtualMachine) machineFilesSet(files *CxIrVirtualMachineFileState) {}
