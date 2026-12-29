package vm

// CxIrVirtualMachineCallFrame is a caller saved by a call. CxIrVirtualMachineCallFrameProgramCounter is where it continues.
type CxIrVirtualMachineCallFrame struct {
	CxIrVirtualMachineCallFrameFunction       uint32
	CxIrVirtualMachineCallFrameProgramCounter uint32
	CxIrVirtualMachineCallFramePointer        uint32
}
