package vm

// OldLoopOperatorExecutor runs the native operator of the atomic operator
// atomicOperatorIndex, expression expressionIndex of CxIrVirtualMachineFunction, on the
// old loop for OpcodeOldLoopOperatorRun, with its operands in the frame at
// CxIrVirtualMachineFramePointer of machine, and may move the heap pointer. It returns
// CxIrRunStopCodeReturn when the run goes on, or the stop that ends the run.
type OldLoopOperatorExecutor func(machine *CxIrVirtualMachine, atomicOperatorIndex uint32, expressionIndex uint32) CxIrRunStopCode
