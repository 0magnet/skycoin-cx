package programrun

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	runstate "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-state-outside-memory"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap and the GC roots. The machine gets the
	// collector of the program, see docs/GarbageCollector.md "The vm".
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	vm "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program-virtual-machine"
)

// executorRunProgressVmPrepare gives the machine the state and the host of its program.
func (progress *ExecutorRunProgress) executorRunProgressVmPrepare() {
	prgrm, machine := progress.executorRunProgressProgram, progress.executorRunProgressMachine
	image := machine.CxIrVirtualMachineImage
	machine.CxIrVirtualMachineResetFon()
	machine.CxIrVirtualMachineHostProvider = prgrm.ProgramHostProviderOf()
	machine.CxIrVirtualMachineStopRequested = &prgrm.ProgramRun.CxIrRunStopRequested
	machine.CxIrVirtualMachineInterruptRequested = &prgrm.ProgramRun.CxIrRunInterruptRequested
	machine.CxIrVirtualMachineInterruptServe = prgrm.ProgramInterruptServe
	machine.CxIrVirtualMachineTerminal = &prgrm.ProgramRun.CxIrRunTerminal
	machine.CxIrVirtualMachineNet = prgrm.ProgramRun.CxIrRunNet
	machine.CxIrVirtualMachineRunState = &prgrm.ProgramRun.CxIrRunState
	machine.CxIrVirtualMachineCxAbiCxIrRunHostReference, machine.CxIrVirtualMachineClockCxAbiCxIrRunHostReference = prgrm.ProgramRun.CxIrRunHostReference, prgrm.ProgramRun.CxIrRunHostReference
	machine.CxIrVirtualMachineFiles = &prgrm.ProgramRun.CxIrRunFiles
	machine.CxIrVirtualMachineHeapFreeRatioMinimum = prgrm.ProgramHeapFreeRatioMinimumOf()
	machine.CxIrVirtualMachineHeapFreeRatioMaximum = prgrm.ProgramHeapFreeRatioMaximumOf()
	if machine.CxIrVirtualMachineExtensionCall == nil {
		machine.CxIrVirtualMachineExtensionCall = prgrm.ProgramExtensionVmCall
	}
	if osprocRun := prgrm.ProgramRun.CxIrRunOsprocRun; osprocRun != nil && machine.CxIrVirtualMachineProgramRun == nil {
		machine.CxIrVirtualMachineProgramRun = func(command []byte, outputSizeMaxBytes int32, timeoutMilliseconds int32, directory []byte) (int32, int32, []byte) {
			return osprocRun(prgrm, command, outputSizeMaxBytes, timeoutMilliseconds, directory)
		}
	}
	if machine.CxIrVirtualMachineOldLoopOperatorRun == nil && image.CxIrImageHeapSizeBytes != 0 {
		machine.CxIrVirtualMachineOldLoopOperatorRun = executorOldLoopOperatorRunner(prgrm)
	}
	if image.CxIrImageHeapSizeBytes != 0 && (len(image.CxIrImageTypeTable) != 0 || machine.CxIrVirtualMachineImageStore != nil) {
		progress.executorRunProgressLibrariesEnd = executorOldLoopLibrariesShare(prgrm, machine)
	}
	if image.CxIrImageHeapSizeBytes != 0 && machine.CxIrVirtualMachineHeapCollector == nil {
		heapStart := ir.CxIrImageHeapStartReadFof(image)
		ast.GarbageCollectorRootsPrepare(prgrm, valuetypes.CxMemoryAddress(image.CxIrImageHeapSizeBytes), valuetypes.CxMemoryAddress(heapStart+image.CxIrImageHeapSizeBytes))
		machine.CxIrVirtualMachineHeapCollector = executorHeapCollector(prgrm)
	}
	progress.executorRunProgressWriter = executorWriter(prgrm, image.CxIrImageOutputMode)
}

// executorRunProgressVmContinue runs *init and main, or goes on with the one
// that waited.
func (progress *ExecutorRunProgress) executorRunProgressVmContinue() (exitCode int32, ended bool) {
	machine := progress.executorRunProgressMachine
	var stop vm.CxIrRunStopCode
	switch initEntry := machine.CxIrVirtualMachineImage.CxIrImageEntryInit; {
	case progress.executorRunProgressStarted:
		stop = machine.CxIrVirtualMachineRunResumeFon()
	case initEntry != ir.CxIrImageFunctionIndexNone:
		stop = machine.CxIrVirtualMachineFunctionExecuteFon(initEntry, 0)
	default:
		stop = progress.executorRunProgressVmMainRun()
	}
	progress.executorRunProgressStarted = true
	for {
		if code, stopEnded := executorVmStopServe(progress.executorRunProgressProgram, machine, progress.executorRunProgressWriter, stop); stopEnded || code != valuetypes.CXSuccess {
			return code, true
		}
		switch {
		case stop == vm.CxIrRunStopCodeTimeWait || stop == vm.CxIrRunStopCodeLlmDecodeWait:
			return valuetypes.CXSuccess, false
		case stop != vm.CxIrRunStopCodeReturn:
			stop = machine.CxIrVirtualMachineRunResumeFon()
		case !progress.executorRunProgressMainStarted:
			stop = progress.executorRunProgressVmMainRun()
		case machine.CxIrVirtualMachineTestFailures > 0:
			return valuetypes.CXAssert, true
		default:
			return valuetypes.CXSuccess, true
		}
	}
}

// executorRunProgressVmMainRun gives the program os.Args and starts main, with
// its frame after the frame of *init.
func (progress *ExecutorRunProgress) executorRunProgressVmMainRun() vm.CxIrRunStopCode {
	machine := progress.executorRunProgressMachine
	image := machine.CxIrVirtualMachineImage
	progress.executorRunProgressMainStarted = true
	if stop := machine.ArgumentsWrite(); stop != vm.CxIrRunStopCodeReturn {
		progress.executorRunProgressProgram.ProgramRun.CxIrRunState.CxRunStateCodeSet(runstate.CxRunStateCodeEndedFault)
		return stop
	}
	framePointer := uint32(0)
	if image.CxIrImageEntryInit != ir.CxIrImageFunctionIndexNone {
		framePointer = image.CxIrImageFunctions[image.CxIrImageEntryInit].CxIrFunctionFrameSizeBytes
	}
	return machine.CxIrVirtualMachineFunctionExecuteFon(image.CxIrImageEntryMain, framePointer)
}
