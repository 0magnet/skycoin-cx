package vm

import (
	objmodel "github.com/skycoin/skycoin-cx/t1-cx-core-objmodel"
	"github.com/skycoin/skycoin-cx/t2-cx-runtime-ir"
)

// functionValueCall runs OpcodeFunctionValueCall, the call of the function
// whose CXFunctionGid is functionGid, with its frame at the stack pointer, where
// OpcodeCallFrame zeroed the parameterBytes of its inputs and outputs and
// OpcodeCallArg wrote the inputs (skycoin-cx#895). The loop resumes in the
// callee, and its OpcodeReturn comes back after this instruction.
func (machine *CxIrVirtualMachine) functionValueCall(functionGid int64, parameterBytes uint32) CxIrRunStopCode {
	image := machine.CxIrVirtualMachineImage
	function := objmodel.GidIndex(functionGid)
	if functionGid == 0 || uint64(function) >= uint64(len(image.CxIrImageFunctions)) || len(image.CxIrImageFunctions[function].CxIrFunctionCode) == 0 ||
		image.CxIrImageFunctions[function].CxIrFunctionFrameSizeBytes < parameterBytes {
		return machine.slowStop(CxIrRunStopCodeFunctionValueNil)
	}
	callee := &image.CxIrImageFunctions[function]
	sp := machine.CxIrVirtualMachineStackPointer
	if machine.CxIrVirtualMachineDepth+1 >= ir.CxIrImageCallDepthMax || uint64(sp)+uint64(callee.CxIrFunctionFrameSizeBytes) > uint64(image.CxIrImageStackSizeBytes) {
		return machine.slowStop(CxIrRunStopCodeStackOverflow)
	}
	memoryZero(machine.CxIrVirtualMachineMemory, sp+parameterBytes, callee.CxIrFunctionFrameSizeBytes-parameterBytes)
	machine.CxIrVirtualMachineFrames[machine.CxIrVirtualMachineDepth] = CxIrVirtualMachineCallFrame{CxIrVirtualMachineCallFrameFunction: machine.CxIrVirtualMachineFunction, CxIrVirtualMachineCallFrameProgramCounter: machine.CxIrVirtualMachineProgramCounter + 1, CxIrVirtualMachineCallFramePointer: machine.CxIrVirtualMachineFramePointer}
	machine.CxIrVirtualMachineDepth++
	machine.CxIrVirtualMachineFunction = function
	machine.CxIrVirtualMachineFramePointer = sp
	machine.CxIrVirtualMachineStackPointer = sp + callee.CxIrFunctionFrameSizeBytes
	machine.cxIrVirtualMachineResumeProgramCounter = 0
	return stopSlow
}
