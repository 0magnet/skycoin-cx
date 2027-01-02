package vm

import (
	"sync/atomic"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-runtime-commands-program-sends-to-host"
	terminal "github.com/skycoin/skycoin-cx/t0-cx-runtime-program-terminal"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	runstate "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-state-outside-memory"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
)

// CxIrVirtualMachine runs one image. CxIrVirtualMachineFrames[:CxIrVirtualMachineDepth] are the callers of
// CxIrVirtualMachineFunction. After a stop, CxIrVirtualMachineFunction, CxIrVirtualMachineProgramCounter,
// CxIrVirtualMachineFramePointer and CxIrVirtualMachineStackPointer say where it stopped.
type CxIrVirtualMachine struct {
	CxIrVirtualMachineImage                *ir.CxIrImage
	CxIrVirtualMachineMemory               []byte
	CxIrVirtualMachineOutput               []byte
	CxIrVirtualMachineTestFailures         uint32
	CxIrVirtualMachineDepth                uint32
	CxIrVirtualMachineFunction             uint32
	CxIrVirtualMachineProgramCounter       uint32
	CxIrVirtualMachineFramePointer         uint32
	CxIrVirtualMachineStackPointer         uint32
	cxIrVirtualMachineResumeProgramCounter uint32
	cxIrVirtualMachineHeapStart            uint32
	cxIrVirtualMachineHeapEnd              uint32
	cxIrVirtualMachinePrintCursor          uint32
	// cxIrVirtualMachineFormatSizeBytes counts the bytes sprintf formatted so far, see
	// formatAppend.
	cxIrVirtualMachineFormatSizeBytes uint32
	// cxIrVirtualMachinePrintPlanScratch holds one value a print plan formats.
	cxIrVirtualMachinePrintPlanScratch [printPlanValueMax]byte
	CxIrVirtualMachineFrames           [ir.CxIrImageCallDepthMax]CxIrVirtualMachineCallFrame
	// CxIrVirtualMachineImageStore holds the images of sys/cxir and sys/compiler and
	// CxIrVirtualMachineImageRunner runs them, nil for an image that enables neither.
	CxIrVirtualMachineImageStore  *ir.CxIrImageStore
	CxIrVirtualMachineImageRunner *CxIrImageExecutor
	// CxIrVirtualMachineCompiler runs the opcodes of sys/compiler, nil where the Go
	// compiler is not linked and for an image CxIrImageExecuteFon runs.
	CxIrVirtualMachineCompiler CompilerOpcodeExecutor
	// CxIrVirtualMachineHostProvider runs the file commands of the slow path, set by
	// the host as CxIrRun.CxIrRunHostCommandExecutor is, docs/Sandbox.md.
	// VIOLATION HOST-099: H, the machine holds the old command layer beside the ABI. It moves to a host package.
	CxIrVirtualMachineHostProvider hostcommand.HostCommandExecutor
	// CxIrVirtualMachineFiles holds the open files and the file log of the program, which
	// an image it runs shares. The host sets it.
	CxIrVirtualMachineFiles *CxIrVirtualMachineFileState
	// VIOLATION HOST-100: H, the machine holds a command of the old layer. It moves to a host package.
	cxIrVirtualMachineCommand hostcommand.HostCommand
	// VIOLATION HOST-101: H, the machine holds a result of the old layer. It moves to a host package.
	cxIrVirtualMachineCommandResult hostcommand.HostCommandResult
	// The heap, see machine-heap-allocate.go. Its fields are those of HeapSegmentStruct
	// of the old loop. CxIrVirtualMachineHeapRequest is the size of the allocation
	// that stopped with CxIrRunStopCodeHeapExhausted.
	CxIrVirtualMachineHeapPointer       valuetypes.CxMemoryAddress
	CxIrVirtualMachineHeapSizeBytes     valuetypes.CxMemoryAddress
	CxIrVirtualMachineHeapPressure      valuetypes.CxMemoryAddress
	CxIrVirtualMachineHeapPressureLimit valuetypes.CxMemoryAddress
	CxIrVirtualMachineHeapRequest       uint64
	CxIrVirtualMachineHeapCollector     HeapCollector
	// CxIrVirtualMachineHeapFreeRatioMinimum and CxIrVirtualMachineHeapFreeRatioMaximum keep the
	// free part of the heap between them after a collection, as the old loop
	// does with the ratios of its program.
	CxIrVirtualMachineHeapFreeRatioMinimum float32
	CxIrVirtualMachineHeapFreeRatioMaximum float32
	// CxIrVirtualMachineInterruptRequested makes the run call CxIrVirtualMachineInterruptServe at
	// the next backward jump once another goroutine sets it. It is never nil.
	CxIrVirtualMachineInterruptRequested      *atomic.Bool
	cxIrVirtualMachineInterruptRequestedNever atomic.Bool
	// CxIrVirtualMachineInterruptServe returns true when the run goes on, for example after the
	// turns of other runs. False or nil stops the run with CxIrRunStopCodeStopRequest.
	CxIrVirtualMachineInterruptServe func() bool
	// CxIrVirtualMachineStopRequested ends the waits of the run once another goroutine sets it. It
	// is never nil.
	// VIOLATION HOST-102: H, another goroutine stops the run at a step that differs by run, needs that step in the record.
	CxIrVirtualMachineStopRequested      *atomic.Bool
	cxIrVirtualMachineStopRequestedNever atomic.Bool
	// CxIrVirtualMachineTerminal is the terminal library of the program, never nil, and
	// CxIrVirtualMachineNet its net library, nil for a program without it. The host sets
	// them.
	// VIOLATION HOST-103: H, the machine holds the terminal of the host. It moves to a host package.
	CxIrVirtualMachineTerminal *terminal.CxIrRunTerminalState
	CxIrVirtualMachineNet      *CxIrVirtualMachineNetState
	// CxIrVirtualMachineRunState is the run state the machine shares with its program,
	// never nil. The host sets it.
	CxIrVirtualMachineRunState *runstate.CxRunState
	// cxIrVirtualMachineRunStateParent is true for an image that another machine runs, whose
	// stops are no state of the run.
	cxIrVirtualMachineRunStateParent bool
	// cxIrVirtualMachineEntry is the function that Run started.
	cxIrVirtualMachineEntry uint32
	// cxIrVirtualMachineTimeWaiting is true from CxIrRunStopCodeTimeWait to the next Resume.
	cxIrVirtualMachineTimeWaiting bool
	// cxIrVirtualMachineDecodeWaiting is true after CxIrRunStopCodeLlmDecodeWait.
	cxIrVirtualMachineDecodeWaiting bool
	// MachineHostAbi is the host ABI of the program, nil for a program without
	// it. The host sets it.
	CxIrVirtualMachineCxAbiCxIrRunHostReference *cxabi.CxAbiCxIrRunHostReference
	// MachineClockHostAbi is the host ABI that the clock opcodes read. An image
	// of sys/cxir has it too and no MachineHostAbi. The host sets it.
	CxIrVirtualMachineClockCxAbiCxIrRunHostReference *cxabi.CxAbiCxIrRunHostReference
	// CxIrVirtualMachineExitCode is the code of the os.ProgramExitWithCode that stopped the run with
	// CxIrRunStopCodeExit.
	CxIrVirtualMachineExitCode int32
	// CxIrVirtualMachineArguments are the program arguments os.Args gets before main, at
	// CxIrVirtualMachineArgumentsAddress, 0 for a program without os.Args. See
	// ArgumentsWrite.
	CxIrVirtualMachineArguments        [][]byte
	CxIrVirtualMachineArgumentsAddress uint32
	// CxIrVirtualMachineProgramRun runs osproc.CommandExecuteWithJoinedOutput for OpcodeOsprocRun, set by the host,
	// nil where the osproc library is not linked.
	// VIOLATION HOST-104: H, the machine holds a function that starts a process. It moves to a host package.
	CxIrVirtualMachineProgramRun OsCommandExecutor
	// CxIrVirtualMachineExtensionCall runs the vm form of a registered function for
	// OpcodeExtensionCall, set by the host, nil where none is registered.
	CxIrVirtualMachineExtensionCall ExtensionFunctionExecutor
	// CxIrVirtualMachineOldLoopOperatorRun runs OpcodeOldLoopOperatorRun, set by the host
	// that compiled the program, nil for a machine without one.
	CxIrVirtualMachineOldLoopOperatorRun OldLoopOperatorExecutor
	// cxIrVirtualMachinePath holds the cleaned path of a file opcode.
	cxIrVirtualMachinePath []byte
	// cxIrVirtualMachineWriteSizeHeaderBytes holds the length os.FileDescriptorWriteByteCountAndString writes before
	// the bytes, as 8 little endian bytes.
	cxIrVirtualMachineWriteSizeHeaderBytes [8]byte
}

// CxIrVirtualMachineMakeFof sizes the memory of a machine for image and gives it an output
// buffer of outputSizeBytes bytes, at least CxIrVirtualMachineOutputMin.
// VIOLATION HOST-105: H, makes a terminal state of the host for every machine. It moves to a host package.
func CxIrVirtualMachineMakeFof(image *ir.CxIrImage, outputSizeBytes int) *CxIrVirtualMachine {
	machine := &CxIrVirtualMachine{CxIrVirtualMachineImage: image}
	machine.cxIrVirtualMachineHeapStart = ir.CxIrImageHeapStartReadFof(image)
	machine.CxIrVirtualMachineHostProvider = machineHostProviderDefault()
	machine.machineFilesSet(&CxIrVirtualMachineFileState{})
	machine.CxIrVirtualMachineHeapFreeRatioMinimum = opcodetable.HeapFreeRatioMinimumDefault
	machine.CxIrVirtualMachineHeapFreeRatioMaximum = opcodetable.HeapFreeRatioMaximumDefault
	machine.CxIrVirtualMachineStopRequested = &machine.cxIrVirtualMachineStopRequestedNever
	machine.CxIrVirtualMachineInterruptRequested = &machine.cxIrVirtualMachineInterruptRequestedNever
	machine.CxIrVirtualMachineTerminal = &terminal.CxIrRunTerminalState{}
	machine.CxIrVirtualMachineRunState = &runstate.CxRunState{}
	machine.cxIrVirtualMachineHeapEnd = machine.cxIrVirtualMachineHeapStart + image.CxIrImageHeapSizeBytes
	machine.CxIrVirtualMachineMemory = make([]byte, int(ir.CxIrImageScratchSegmentStartReadFof(image))+int(image.CxIrImageScratchSizeBytes)+ir.CxIrImageCheckTailSizeBytes)
	machine.CxIrVirtualMachineOutput = make([]byte, 0, max(outputSizeBytes, CxIrVirtualMachineOutputMin))
	if ir.CxIrImageCxirPackageEnabledCheckFof(image) || ir.CxIrImageCompilerPackageEnabledCheckFof(image) {
		machine.CxIrVirtualMachineImageStore = ir.CxIrImageStoreMakeFof(ir.CxIrImageStoreRoomDefault)
		machine.CxIrVirtualMachineImageStore.CxIrImageStoreCurrentImageSetFon(image)
		machine.CxIrVirtualMachineImageRunner = CxIrImageExecutorMakeFof(machine.CxIrVirtualMachineImageStore, &image.CxIrImageOperationsEnabled)
	}
	machine.CxIrVirtualMachineResetFon()
	return machine
}

// CxIrVirtualMachineResetFon clears the stack, the output, the test count and the heap and reloads
// the data segment and the type table.
func (machine *CxIrVirtualMachine) CxIrVirtualMachineResetFon() {
	image := machine.CxIrVirtualMachineImage
	clear(machine.CxIrVirtualMachineMemory[:image.CxIrImageInitialMemoryStart])
	copy(machine.CxIrVirtualMachineMemory[image.CxIrImageInitialMemoryStart:machine.cxIrVirtualMachineHeapStart], image.CxIrImageInitialMemory)
	copy(machine.CxIrVirtualMachineMemory[ir.CxIrImageTypeTableStartReadFof(image):], image.CxIrImageTypeTable)
	machine.CxIrVirtualMachineOutput = machine.CxIrVirtualMachineOutput[:0]
	machine.cxIrVirtualMachinePrintCursor = 0
	machine.cxIrVirtualMachineFormatSizeBytes = 0
	machine.CxIrVirtualMachineTestFailures = 0
	machine.cxIrVirtualMachineTimeWaiting = false
	machine.cxIrVirtualMachineDecodeWaiting = false
	machine.CxIrVirtualMachineDepth = 0
	machine.heapReset()
}

// CxIrVirtualMachineFunctionExecuteFon runs function entry with its frame at framePointer until it returns
// or the run stops, and returns the stop. machine.CxIrVirtualMachineProgramCounter holds the pc of
// the instruction that stopped.
func (machine *CxIrVirtualMachine) CxIrVirtualMachineFunctionExecuteFon(entry uint32, framePointer uint32) CxIrRunStopCode {
	image := machine.CxIrVirtualMachineImage
	machine.CxIrVirtualMachineDepth = 0
	machine.CxIrVirtualMachineFunction = entry
	machine.cxIrVirtualMachineEntry = entry
	machine.CxIrVirtualMachineProgramCounter = 0
	machine.CxIrVirtualMachineFramePointer = framePointer
	machine.CxIrVirtualMachineStackPointer = framePointer + image.CxIrImageFunctions[entry].CxIrFunctionFrameSizeBytes
	if machine.CxIrVirtualMachineStackPointer > image.CxIrImageStackSizeBytes || machine.CxIrVirtualMachineStackPointer < framePointer {
		machine.CxIrVirtualMachineStackPointer = framePointer
		machine.runStateCodeStopSet(CxIrRunStopCodeStackOverflow)
		return CxIrRunStopCodeStackOverflow
	}
	machine.cxIrVirtualMachineResumeProgramCounter = 0
	return machine.CxIrVirtualMachineRunResumeFon()
}

// CxIrVirtualMachineRunResumeFon continues a run after a resumable stop.
func (machine *CxIrVirtualMachine) CxIrVirtualMachineRunResumeFon() CxIrRunStopCode {
	if machine.cxIrVirtualMachineTimeWaiting && !machine.clockWaitFinish() || machine.cxIrVirtualMachineDecodeWaiting && !machine.decodeWaitFinish() {
		machine.runStateCodeStopSet(CxIrRunStopCodeStopRequest)
		return CxIrRunStopCodeStopRequest
	}
	if !machine.cxIrVirtualMachineRunStateParent {
		machine.CxIrVirtualMachineRunState.CxRunStateCodeSet(runstate.CxRunStateCodeInstructionsExecute)
	}
	for {
		stop := machine.loop()
		machine.cxIrVirtualMachineResumeProgramCounter--
		machine.CxIrVirtualMachineProgramCounter = machine.cxIrVirtualMachineResumeProgramCounter
		switch stop {
		case stopHostAbi:
			if machine.CxIrVirtualMachineRunState.CxRunStateShortCommandsShown() {
				stop = machine.hostAbiOpcodeShownRun()
			} else {
				stop = machine.hostAbiOpcodeRun()
			}
		case stopSlow:
			stop = machine.slow()
		case CxIrRunStopCodeStopRequest:
			if machine.CxIrVirtualMachineInterruptServe != nil && machine.CxIrVirtualMachineInterruptServe() {
				// The jump that saw the request runs again.
				stop = stopSlow
			}
		}
		if stop != stopSlow {
			machine.runStateCodeStopSet(stop)
			return stop
		}
	}
}

// TestDescriptionBytes returns the message of the test that stopped the run, the
// bytes of a str in memory. It is empty for an empty or null str.
func (machine *CxIrVirtualMachine) TestDescriptionBytes() []byte {
	in := &machine.CxIrVirtualMachineImage.CxIrImageFunctions[machine.CxIrVirtualMachineFunction].CxIrFunctionCode[machine.CxIrVirtualMachineProgramCounter]
	address := in.CxIrInstructionC
	if in.CxIrInstructionMode&ir.CxIrInstructionModeFrameC != 0 {
		address += machine.CxIrVirtualMachineFramePointer
	}
	return memoryStr(machine.CxIrVirtualMachineMemory, address)
}

// stopAt saves where the loop stopped. pc is one past the instruction, and
// Resume steps it back, out of the loop.
func (machine *CxIrVirtualMachine) stopAt(stop CxIrRunStopCode, pc uint32, fp uint32, sp uint32) CxIrRunStopCode {
	machine.cxIrVirtualMachineResumeProgramCounter = pc
	machine.CxIrVirtualMachineFramePointer = fp
	machine.CxIrVirtualMachineStackPointer = sp
	return stop
}
