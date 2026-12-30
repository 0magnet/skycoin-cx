//go:build cxcore && !cxcorelibrarynet

package vm

// CxIrVirtualMachineNetState is empty in a core built without cxcorelibrarynet, which
// links no socket code.
type CxIrVirtualMachineNetState = struct{}
