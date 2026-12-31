package programrun

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap and the GC roots. An operator the old loop runs
	// for vm allocates on the heap of the machine, see docs/GarbageCollector.md "The vm".
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	compileropcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-compiler-opcodes"
	cxiropcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-cxir-opcodes"
	vm "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program-virtual-machine"
)

// executorOldLoopOperatorRunner returns the vm.OldLoopOperatorExecutor of a vm
// run of prgrm. The image keeps the memory layout of the old loop, so the
// operator runs on the memory of the machine: prgrm.Memory is that memory up
// to the heap size, with room up to the heap cap, and the heap pointer, size
// and pressure go over and back. A callback the operator makes runs on the
// old loop with its frame at the stack pointer of the machine, and returns to
// the call of the operator, which the first call of the old loop names.
// Nothing collects inside, as SequenceAllocate never collects and the loop of
// a callback does not tick. The OpcodeHeapCollect after the operator does.
// See docs/IR.md "Old loop operators".
// GCREACH: the heap pressure of the machine goes to the old loop and back, so
// the collector of the machine sees what the operator allocated.
func executorOldLoopOperatorRunner(prgrm *ast.CXProgram) vm.OldLoopOperatorExecutor {
	return func(machine *vm.CxIrVirtualMachine, atomicOperatorIndex uint32, expressionIndex uint32) vm.CxIrRunStopCode {
		image := machine.CxIrVirtualMachineImage
		heapStart := uint64(ir.CxIrImageHeapStartReadFof(image))
		memory, heap, stackPointer := prgrm.Memory, prgrm.Heap, prgrm.Stack.Pointer
		call, callStackTop := prgrm.ProgramRun.CxIrRunCallStack[0], prgrm.ProgramRun.CxIrRunCallStackTop
		prgrm.ProgramRun.CxIrRunCallStack[0] = ast.CXCall{Function: prgrm.CXProgramFunctionSlotGid(machine.CxIrVirtualMachineFunction), ExpressionIndex: int(expressionIndex), FramePointer: valuetypes.CxMemoryAddress(machine.CxIrVirtualMachineFramePointer)}
		prgrm.ProgramRun.CxIrRunCallStackTop = 0
		prgrm.Memory = machine.CxIrVirtualMachineMemory[: heapStart+uint64(machine.CxIrVirtualMachineHeapSizeBytes) : heapStart+uint64(image.CxIrImageHeapSizeBytes)]
		prgrm.Heap.Pointer = machine.CxIrVirtualMachineHeapPointer
		prgrm.Heap.SizeBytes = machine.CxIrVirtualMachineHeapSizeBytes
		prgrm.Heap.Pressure = machine.CxIrVirtualMachineHeapPressure
		prgrm.Heap.Max = valuetypes.CxMemoryAddress(image.CxIrImageHeapSizeBytes)
		prgrm.Stack.Pointer = valuetypes.CxMemoryAddress(machine.CxIrVirtualMachineStackPointer)
		ast.AtomicOperatorNativeRun(prgrm, int(atomicOperatorIndex), valuetypes.CxMemoryAddress(machine.CxIrVirtualMachineFramePointer))
		machine.CxIrVirtualMachineHeapPointer = prgrm.Heap.Pointer
		machine.CxIrVirtualMachineHeapSizeBytes = prgrm.Heap.SizeBytes
		machine.CxIrVirtualMachineHeapPressure = prgrm.Heap.Pressure
		prgrm.Memory, prgrm.Heap, prgrm.Stack.Pointer = memory, heap, stackPointer
		prgrm.ProgramRun.CxIrRunCallStack[0], prgrm.ProgramRun.CxIrRunCallStackTop = call, callStackTop

		switch {
		case prgrm.RuntimeFaultRaised():
			return vm.CxIrRunStopCodeOldLoopOperatorFault
		case prgrm.ProgramRun.CxIrRunExitCalled:
			machine.CxIrVirtualMachineExitCode = prgrm.ProgramRun.CxIrRunExitCode
			return vm.CxIrRunStopCodeExit
		case prgrm.ProgramRun.CxIrRunStopped:
			return vm.CxIrRunStopCodeStopRequest
		}
		if prgrm.ProgramRun.CxIrRunAssertFailed {
			// A failed test in a callback, which the old loop printed.
			prgrm.ProgramRun.CxIrRunAssertFailed = false
			machine.CxIrVirtualMachineTestFailures++
		}
		return vm.CxIrRunStopCodeReturn
	}
}

// executorOldLoopLibrariesShare gives the old loop the type table, image store
// and image of machine, so a callback an operator makes finds the types and
// images the program made on vm. It returns what takes them back.
func executorOldLoopLibrariesShare(prgrm *ast.CXProgram, machine *vm.CxIrVirtualMachine) (end func()) {
	image, state := machine.CxIrVirtualMachineImage, compileropcodes.LibraryStateOf(prgrm)
	if tableStart := ir.CxIrImageTypeTableStartReadFof(image); len(image.CxIrImageTypeTable) != 0 {
		tableEnd := ir.CxIrImageScratchSegmentStartReadFof(image)
		prgrm.ProgramReflectTableSet(ast.ReflectTable{ReflectTableBytes: machine.CxIrVirtualMachineMemory[tableStart:tableEnd:tableEnd], ReflectTableTypes: ast.ReflectTableBuild(prgrm).ReflectTableTypes})
	}
	if machine.CxIrVirtualMachineImageStore != nil {
		*cxiropcodes.LibraryStateOf(prgrm) = cxiropcodes.LibraryState{LibraryImageStore: machine.CxIrVirtualMachineImageStore, LibraryImageRunner: machine.CxIrVirtualMachineImageRunner, LibraryImageCurrent: image}
	}
	if machine.CxIrVirtualMachineCompiler != nil {
		state.LibraryTypeTable = prgrm.ProgramReflectTableOf().ReflectTableBytes
		state.LibraryImageStore = machine.CxIrVirtualMachineImageStore
	}
	return func() {
		prgrm.ProgramReflectTableSet(ast.ReflectTable{})
		*cxiropcodes.LibraryStateOf(prgrm) = cxiropcodes.LibraryState{}
		if machine.CxIrVirtualMachineCompiler != nil {
			state.LibraryTypeTable, state.LibraryImageStore = nil, nil
		}
	}
}
