package vm

import (
	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	terminal "github.com/skycoin/skycoin-cx/t0-cx-runtime-program-terminal"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	runstate "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-state-outside-memory"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
)

// CxIrImageExecutor runs an image of sys/cxir in a fresh machine and gives back
// its exit code (decision D153). The image passes ir.CxIrImageCheckFon, the loader
// check of an image file, and may only use the library operations the
// running program enables, CxIrImageExecutorOperations. The machine it runs on
// has no runner, so an image it runs cannot run another.
type CxIrImageExecutor struct {
	CxIrImageExecutorStore      *ir.CxIrImageStore
	CxIrImageExecutorOperations opcodetable.OpcodeSet
	cxIrImageExecutorMachine    CxIrVirtualMachine
	cxIrImageExecutorMemory     []byte
	cxIrImageExecutorLabels     []uint64
	cxIrImageExecutorGid        int64
	cxIrImageExecutorActive     bool
	cxIrImageExecutorStarted    bool
	cxIrImageExecutorMain       bool
}

// CxIrImageExecutorMakeFof returns a runner of the images of store for a program that
// enables operations, with its machine and output buffer made.
func CxIrImageExecutorMakeFof(store *ir.CxIrImageStore, operations *opcodetable.OpcodeSet) *CxIrImageExecutor {
	runner := &CxIrImageExecutor{CxIrImageExecutorStore: store, CxIrImageExecutorOperations: *operations}
	runner.cxIrImageExecutorMemory = make([]byte, ImageRunMemoryMax+ir.CxIrImageCheckTailSizeBytes)
	runner.cxIrImageExecutorLabels = make([]uint64, store.CxIrImageStoreRoom.CxIrImageStoreRoomInstructions/64+1)
	runner.cxIrImageExecutorMachine.CxIrVirtualMachineOutput = make([]byte, 0, CxIrVirtualMachineOutputMin)
	runner.cxIrImageExecutorMachine.CxIrVirtualMachineHeapFreeRatioMinimum = opcodetable.HeapFreeRatioMinimumDefault
	runner.cxIrImageExecutorMachine.CxIrVirtualMachineHeapFreeRatioMaximum = opcodetable.HeapFreeRatioMaximumDefault
	runner.cxIrImageExecutorMachine.CxIrVirtualMachineStopRequested = &runner.cxIrImageExecutorMachine.cxIrVirtualMachineStopRequestedNever
	runner.cxIrImageExecutorMachine.CxIrVirtualMachineInterruptRequested = &runner.cxIrImageExecutorMachine.cxIrVirtualMachineInterruptRequestedNever
	runner.cxIrImageExecutorMachine.cxIrVirtualMachineRunStateParent = true
	return runner
}

// imageRunnerStart checks the image of imageGid and loads it into the
// machine, false when it is refused and must not run.
func (runner *CxIrImageExecutor) imageRunnerStart(current *ir.CxIrImage, imageGid int64) bool {
	image := runner.CxIrImageExecutorStore.CxIrImageStoreImageRunStartFon(current, imageGid)
	if image == nil {
		return false
	}
	memorySizeBytes := uint64(ir.CxIrImageScratchSegmentStartReadFof(image)) + uint64(image.CxIrImageScratchSizeBytes)
	if !ir.CxIrImageLibraryOpcodesAllowedCheckFof(image, &runner.CxIrImageExecutorOperations) || ir.CxIrImageCompilerPackageEnabledCheckFof(image) || ir.CxIrImageCheckLabelWordCountComputeFof(image) > len(runner.cxIrImageExecutorLabels) ||
		ir.CxIrImageCheckFon(image, runner.cxIrImageExecutorLabels) != ir.CxIrImageCheckProblemNone || memorySizeBytes > ImageRunMemoryMax {
		runner.CxIrImageExecutorStore.CxIrImageStoreImageRunEndFon(imageGid)
		return false
	}
	machine := &runner.cxIrImageExecutorMachine
	machine.CxIrVirtualMachineImage = image
	machine.cxIrVirtualMachineHeapStart = ir.CxIrImageHeapStartReadFof(image)
	machine.cxIrVirtualMachineHeapEnd = machine.cxIrVirtualMachineHeapStart + image.CxIrImageHeapSizeBytes
	machine.CxIrVirtualMachineHeapSizeBytes = 0
	machine.CxIrVirtualMachineMemory = runner.cxIrImageExecutorMemory[:memorySizeBytes+ir.CxIrImageCheckTailSizeBytes]
	clear(machine.CxIrVirtualMachineMemory)
	machine.CxIrVirtualMachineImageStore = runner.CxIrImageExecutorStore
	machine.CxIrVirtualMachineImageRunner = nil
	machine.CxIrVirtualMachineCompiler = nil
	output := machine.CxIrVirtualMachineOutput
	machine.CxIrVirtualMachineResetFon()
	machine.CxIrVirtualMachineOutput = output
	runner.cxIrImageExecutorGid = imageGid
	runner.cxIrImageExecutorActive = true
	runner.cxIrImageExecutorStarted = false
	runner.cxIrImageExecutorMain = image.CxIrImageEntryInit == ir.CxIrImageFunctionIndexNone
	return true
}

// imageRunnerResume runs the loaded image until it ends or stops with a
// full output or a flush, which the caller serves before it resumes. It
// returns the stop, whether the image ended, and its exit code when it did.
// A failed test counts and goes on, and an error ends the image with the
// exit code of its stop, printing nothing.
func (runner *CxIrImageExecutor) imageRunnerResume() (CxIrRunStopCode, bool, int32) {
	machine := &runner.cxIrImageExecutorMachine
	image := machine.CxIrVirtualMachineImage
	var stop CxIrRunStopCode
	switch {
	case runner.cxIrImageExecutorStarted:
		stop = machine.CxIrVirtualMachineRunResumeFon()
	case runner.cxIrImageExecutorMain:
		stop = machine.CxIrVirtualMachineFunctionExecuteFon(image.CxIrImageEntryMain, runner.imageRunnerMainFramePointer())
	default:
		stop = machine.CxIrVirtualMachineFunctionExecuteFon(image.CxIrImageEntryInit, 0)
	}
	runner.cxIrImageExecutorStarted = true
	for {
		switch {
		case stop == CxIrRunStopCodeOutputFull || stop == CxIrRunStopCodeOutputFlush:
			return stop, false, 0
		case stop == CxIrRunStopCodeTestFailed:
			stop = machine.CxIrVirtualMachineRunResumeFon()
			continue
		case stop == CxIrRunStopCodeReturn && !runner.cxIrImageExecutorMain:
			runner.cxIrImageExecutorMain = true
			stop = machine.CxIrVirtualMachineFunctionExecuteFon(image.CxIrImageEntryMain, runner.imageRunnerMainFramePointer())
			continue
		}
		code := CxIrRunStopExitCodes[stop]
		if stop == CxIrRunStopCodeReturn && machine.CxIrVirtualMachineTestFailures > 0 {
			code = valuetypes.CXAssert
		}
		runner.cxIrImageExecutorActive = false
		runner.CxIrImageExecutorStore.CxIrImageStoreImageRunEndFon(runner.cxIrImageExecutorGid)
		return stop, true, code
	}
}

// imageRunnerMainFramePointer is where the frame of main starts, after the
// frame of *init when the image has one.
func (runner *CxIrImageExecutor) imageRunnerMainFramePointer() uint32 {
	image := runner.cxIrImageExecutorMachine.CxIrVirtualMachineImage
	if image.CxIrImageEntryInit == ir.CxIrImageFunctionIndexNone {
		return 0
	}
	return image.CxIrImageFunctions[image.CxIrImageEntryInit].CxIrFunctionFrameSizeBytes
}

// CxIrImageExecuteFon runs the image of imageGid to its end for a caller that is
// not a machine, the old loop, passing its output to write at every stop.
// It returns the exit code, -1 when the image is refused. current is the
// image of the caller, nil when it has none, and terminalState, netState,
// files and runState are its libraries, which the image shares.
// VIOLATION HOST-092: H, gives an image a terminal state of the host. It moves to a host package.
func (runner *CxIrImageExecutor) CxIrImageExecuteFon(current *ir.CxIrImage, imageGid int64, terminalState *terminal.CxIrRunTerminalState, netState *CxIrVirtualMachineNetState, files *CxIrVirtualMachineFileState, runState *runstate.CxRunState, clockHostAbi *cxabi.CxAbiCxIrRunHostReference, write func([]byte)) int32 {
	if runner.cxIrImageExecutorActive || !runner.imageRunnerStart(current, imageGid) {
		return -1
	}
	machine := &runner.cxIrImageExecutorMachine
	machine.CxIrVirtualMachineTerminal, machine.CxIrVirtualMachineNet, machine.CxIrVirtualMachineRunState, machine.CxIrVirtualMachineClockCxAbiCxIrRunHostReference = terminalState, netState, runState, clockHostAbi
	machine.machineFilesSet(files)
	for {
		_, done, code := runner.imageRunnerResume()
		write(machine.CxIrVirtualMachineOutput)
		machine.CxIrVirtualMachineOutput = machine.CxIrVirtualMachineOutput[:0]
		if done {
			return code
		}
	}
}
