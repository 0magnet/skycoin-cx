package printer

import (
	"fmt"
	"io"
	"runtime/debug"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
	vm "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program-virtual-machine"
)

// VmStopDescription is what vm prints after the error string for stop.
func VmStopDescription(stop vm.CxIrRunStopCode) vm.CxIrRunStopDescriptionText {
	return vm.CxIrRunStopDescriptions[stop]
}

// printerVmStopLine returns the file and line of the instruction machine
// stopped at, "" and 0 when it has none, as PreviousCXLineGet gives them.
func printerVmStopLine(machine *vm.CxIrVirtualMachine) (ast.CXSourceFilePathText, int) {
	image := machine.CxIrVirtualMachineImage
	line, found := ir.CxIrSourceLineAtProgramCounterReadFof(image, machine.CxIrVirtualMachineFunction, machine.CxIrVirtualMachineProgramCounter)
	if !found {
		return "", 0
	}
	return ast.CXSourceFilePathText(image.CxIrImageFileNames[line.CxIrSourceLineFile]), int(line.CxIrSourceLineSourceIndex)
}

// VmTestFailureWrite writes a failed test to out as assert in
// t2-cx-runtime-language-opcodes does.
func VmTestFailureWrite(out io.Writer, machine *vm.CxIrVirtualMachine) {
	fileName, lineSourceIndex := printerVmStopLine(machine)
	testDescription := machine.TestDescriptionBytes()
	if len(testDescription) > 0 {
		printerTextWrite(out, fmt.Sprintf("%s: %d: result was not equal to the expected value; %s\n", fileName, lineSourceIndex, testDescription))
	} else {
		printerTextWrite(out, fmt.Sprintf("%s: %d: result was not equal to the expected value\n", fileName, lineSourceIndex))
	}
}

// printerTextWrite writes text to out. A failed write is dropped, as a
// failed print is.
func printerTextWrite(out io.Writer, text string) {
	if _, err := io.WriteString(out, text); err != nil {
		return
	}
}

// VmErrorPrint prints the runtime error vm stopped with as the old
// loop prints it, the call stack included. StackPrint reads the old
// program state, so the vm memory and frames are copied into prgrm first.
// VIOLATION HOST-115: E, gives the Go stack to the writer of the run for --debug, no program sees it.
func VmErrorPrint(prgrm *ast.CXProgram, machine *vm.CxIrVirtualMachine, stop vm.CxIrRunStopCode) {
	image := machine.CxIrVirtualMachineImage
	fileName, lineSourceIndex := printerVmStopLine(machine)
	code := int(vm.CxIrRunStopExitCodes[stop])
	var stopDescription any = vm.CxIrRunStopDescriptions[stop]
	stackPrint := true
	switch stop {
	case vm.CxIrRunStopCodeHeapExhausted:
		stopDescription = vm.CxIrRunStopDescriptionText(ast.RuntimeOutOfMemory{RuntimeOutOfMemoryRequest: machine.CxIrVirtualMachineHeapRequest, RuntimeOutOfMemoryTaken: machine.CxIrVirtualMachineHeapPointer, RuntimeOutOfMemoryCap: valuetypes.CxMemoryAddress(image.CxIrImageHeapSizeBytes)}.Error())
	case vm.CxIrRunStopCodeOldLoopOperatorFault:
		// The operator ran on the old loop, which recorded the error.
		record := &prgrm.ProgramRun.CxIrRunRuntimeError
		code, stopDescription, stackPrint = record.RuntimeErrorRecordCode, record.RuntimeErrorRecordPanicValue, record.RuntimeErrorRecordStackPrint
	}
	printerTextWrite(prgrm.ProgramStdoutWriterOf(), fmt.Sprintf("%s, %s, %v", ErrorHeader(fileName, lineSourceIndex), ast.ErrorString(code), stopDescription))
	if !stackPrint {
		return
	}

	end := ir.CxIrImageHeapStartReadFof(image)
	if image.CxIrImageHeapSizeBytes != 0 {
		// The stack print reads slices and strs on the heap.
		end += uint32(machine.CxIrVirtualMachineHeapSizeBytes)
		prgrm.Heap.Pointer, prgrm.Heap.SizeBytes = machine.CxIrVirtualMachineHeapPointer, machine.CxIrVirtualMachineHeapSizeBytes
	}
	if missing := int(end) - len(prgrm.Memory); missing > 0 {
		prgrm.Memory = append(prgrm.Memory, make([]byte, missing)...)
	}
	copy(prgrm.Memory, machine.CxIrVirtualMachineMemory[:end])
	depth := machine.CxIrVirtualMachineDepth
	for i := uint32(0); i < depth; i++ {
		frame := &machine.CxIrVirtualMachineFrames[i]
		prgrm.ProgramRun.CxIrRunCallStack[i].Function = prgrm.CXProgramFunctionSlotGid(frame.CxIrVirtualMachineCallFrameFunction)
		prgrm.ProgramRun.CxIrRunCallStack[i].FramePointer = valuetypes.CxMemoryAddress(frame.CxIrVirtualMachineCallFramePointer)
	}
	prgrm.ProgramRun.CxIrRunCallStack[depth].Function = prgrm.CXProgramFunctionSlotGid(machine.CxIrVirtualMachineFunction)
	prgrm.ProgramRun.CxIrRunCallStack[depth].FramePointer = valuetypes.CxMemoryAddress(machine.CxIrVirtualMachineFramePointer)
	prgrm.ProgramRun.CxIrRunCallStackTop = valuetypes.CxMemoryAddress(depth)
	prgrm.Stack.Pointer = valuetypes.CxMemoryAddress(machine.CxIrVirtualMachineStackPointer)
	StackPrint(prgrm)

	if prgrm.ProgramDebugGoStack {
		printerTextWrite(prgrm.ProgramStderrWriterOf(), string(debug.Stack()))
	}
}
