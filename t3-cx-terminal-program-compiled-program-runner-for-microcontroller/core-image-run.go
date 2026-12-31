// Command cx-core-image runs a CX program image on vm. It has no parser, no
// compiler and no AST, so it builds with TinyGo for microcontrollers, see
// docs/Microcontrollers.md. cx build --target=image writes the image.
package main

import (
	"os"
	"strconv"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	output "github.com/skycoin/skycoin-cx/t0-cx-runtime-program-output-writer"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
	vm "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program-virtual-machine"
)

// coreImageOutputSizeBytes is the output buffer of the machine. It is small, as
// a microcontroller has little memory, and the run drains it when full.
const coreImageOutputSizeBytes = 1024

func main() {
	coreImageMarkerBegin()
	code := coreImageRun()
	coreImageMarkerExit(code)
	os.Exit(int(code))
}

// coreImageRun decodes the image, runs it and returns the exit code. The
// image comes from coreImageFileRead, embedded or named on the command line.
func coreImageRun() int32 {
	file, args, problem := coreImageFileRead()
	if problem != "" {
		coreImageWrite(os.Stderr, "cx-core-image: "+problem+"\n")
		return valuetypes.CXCompilationError
	}
	image, fileProblem := ir.CxIrImageFromFileBytesDecodeFof(file)
	if fileProblem != ir.CxIrImageFileProblemNone {
		coreImageWrite(os.Stderr, "cx-core-image: "+coreImageOutputText(ir.CxIrImageFileProblemDescriptionTexts[fileProblem])+"\n")
		return valuetypes.CXCompilationError
	}
	checkProblem := ir.CxIrImageCheckFon(&image, make([]uint64, ir.CxIrImageCheckLabelWordCountComputeFof(&image)))
	if checkProblem == ir.CxIrImageCheckProblemNone {
		checkProblem = ir.CxIrImageNamesCheckFof(&image)
	}
	if checkProblem != ir.CxIrImageCheckProblemNone {
		coreImageWrite(os.Stderr, "cx-core-image: "+coreImageOutputText(ir.CxIrImageCheckProblemDescriptionTexts[checkProblem])+"\n")
		return valuetypes.CXCompilationError
	}
	for _, unlinked := range coreImageLibrariesUnlinked {
		if coreImageOpcodesEnabled(&image.CxIrImageOperationsEnabled, unlinked.coreImageLibraryOpcodeFirst, unlinked.coreImageLibraryOpcodeLast) {
			coreImageWrite(os.Stderr, "cx-core-image: the image enables the "+coreImageOutputText(opcodetable.LibraryTable[unlinked.coreImageLibraryCode-1].LibraryDefinitionName)+" library, which cx-core-image does not link\n")
			return valuetypes.CXRuntimeLibraryDisabled
		}
	}
	machine := vm.CxIrVirtualMachineMakeFof(&image, coreImageOutputSizeBytes)
	machine.CxIrVirtualMachineTerminal.ArgsSet(args)
	if coreImageClockRead(&image) {
		machine.CxIrVirtualMachineClockCxAbiCxIrRunHostReference = cxabi.CxAbiCxIrRunHostReferenceMakeFon(cxAbiHostImageClock{})
	}
	return coreImageMachineRun(machine, output.CxIrRunOutputWriterMakeFon(os.Stdout, image.CxIrImageOutputMode))
}

// coreImageMachineRun runs the init entry and then main, as
// ExecutorVmRunMachine of t3-cx-terminal-program-virtual-machine-or-interpreter-choice does.
func coreImageMachineRun(machine *vm.CxIrVirtualMachine, writer *output.CxIrRunOutputWriter) int32 {
	image := machine.CxIrVirtualMachineImage
	framePointer := uint32(0)
	if image.CxIrImageEntryInit != ir.CxIrImageFunctionIndexNone {
		if code, ended := coreImageEntryRun(machine, writer, image.CxIrImageEntryInit, 0); ended || code != valuetypes.CXSuccess {
			return code
		}
		framePointer = image.CxIrImageFunctions[image.CxIrImageEntryInit].CxIrFunctionFrameSizeBytes
	}
	if code, ended := coreImageEntryRun(machine, writer, image.CxIrImageEntryMain, framePointer); ended || code != valuetypes.CXSuccess {
		return code
	}
	if machine.CxIrVirtualMachineTestFailures > 0 {
		return valuetypes.CXAssert
	}
	return valuetypes.CXSuccess
}

// coreImageEntryRun runs one entry, passing the output to writer at every
// stop, and waiting until it is written at every stop but a full output.
// An error prints the line a native program prints, with no call stack,
// as the image holds no variable values to print. ended is an os.ProgramExitWithCode.
func coreImageEntryRun(machine *vm.CxIrVirtualMachine, writer *output.CxIrRunOutputWriter, entry uint32, framePointer uint32) (code int32, ended bool) {
	stop := machine.CxIrVirtualMachineFunctionExecuteFon(entry, framePointer)
	for {
		if stop == vm.CxIrRunStopCodeOutputFull {
			writer.CxIrRunOutputWriterBytesWriteFon(machine.CxIrVirtualMachineOutput)
		} else {
			writer.CxIrRunOutputWriterFlushFon(machine.CxIrVirtualMachineOutput)
		}
		machine.CxIrVirtualMachineOutput = machine.CxIrVirtualMachineOutput[:0]
		switch {
		case stop == vm.CxIrRunStopCodeReturn:
			return valuetypes.CXSuccess, false
		case stop == vm.CxIrRunStopCodeExit:
			return machine.CxIrVirtualMachineExitCode, true
		case stop == vm.CxIrRunStopCodeTestFailed:
			coreImageTestFailurePrint(machine)
		case !vm.CxIrRunStopCodeResumableCheckFof(stop):
			coreImageErrorPrint(machine, stop)
			return vm.CxIrRunStopExitCodes[stop], false
		}
		stop = machine.CxIrVirtualMachineRunResumeFon()
	}
}

// coreImageStopLine returns the file and line of the instruction the
// machine stopped at, "" and 0 when it has none.
func coreImageStopLine(machine *vm.CxIrVirtualMachine) (coreImageOutputText, coreImageOutputText) {
	image := machine.CxIrVirtualMachineImage
	line, found := ir.CxIrSourceLineAtProgramCounterReadFof(image, machine.CxIrVirtualMachineFunction, machine.CxIrVirtualMachineProgramCounter)
	if !found {
		return "", "0"
	}
	return coreImageOutputText(image.CxIrImageFileNames[line.CxIrSourceLineFile]), coreImageOutputText(strconv.FormatUint(uint64(line.CxIrSourceLineSourceIndex), 10))
}

// coreImageTestFailurePrint prints a failed test as
// VmTestFailurePrint of t2-cx-runtime-program-error-printer does.
func coreImageTestFailurePrint(machine *vm.CxIrVirtualMachine) {
	fileName, lineSourceIndexText := coreImageStopLine(machine)
	text := fileName + ": " + lineSourceIndexText + ": result was not equal to the expected value"
	if testDescription := machine.TestDescriptionBytes(); len(testDescription) > 0 {
		text += "; " + coreImageOutputText(testDescription)
	}
	coreImageWrite(os.Stdout, text+"\n")
}

// coreImageErrorPrint prints the error line of stop as a native program
// prints it, see docs/LlvmTarget.md.
func coreImageErrorPrint(machine *vm.CxIrVirtualMachine, stop vm.CxIrRunStopCode) {
	fileName, lineSourceIndexText := coreImageStopLine(machine)
	errorText, found := opcodetable.ErrorStrings[int(vm.CxIrRunStopExitCodes[stop])]
	if !found {
		errorText = opcodetable.ErrorStrings[valuetypes.CXRuntimeError]
	}
	coreImageWrite(os.Stdout, "error: "+fileName+":"+lineSourceIndexText+", "+coreImageOutputText(errorText)+", "+coreImageOutputText(vm.CxIrRunStopDescriptions[stop])+"\n")
}

// coreImageLibrariesUnlinked are the system libraries whose opcodes the vm
// of this command leaves out, as it builds with the cxcore tag and no
// cxcorelibrary tag. Cipher runs inside the vm and needs no tag. The ranges
// keep the opcode tables of t1-cx-compiler-opcode-table, 36 KB, out of a microcontroller.
// The compiler library drives the Go compiler, which no image runner links.
var coreImageLibrariesUnlinked = [...]coreImageLibrary{
	{opcodetable.LibraryCodeFile, opcodetable.OpcodeFileGetWorkingDirectory, opcodetable.OpcodeFileRemove},
	{opcodetable.LibraryCodeFile, opcodetable.OpcodeFileDirectoryCreate, opcodetable.OpcodeFileDirectoryList},
	{opcodetable.LibraryCodeNet, opcodetable.OpcodeNetUpdate, opcodetable.OpcodeNetUDPPeerResolve},
	{opcodetable.LibraryCodeNet, opcodetable.OpcodeNetWriteWaitSet, opcodetable.OpcodeNetReadPauseSet},
	{opcodetable.LibraryCodeCompiler, opcodetable.OpcodeCompilerCxCompilerSourceFileAppend, opcodetable.OpcodeCompilerCxCompilerAstRelease},
	{opcodetable.LibraryCodeHostAbi, opcodetable.OpcodeHostAbiFirst, opcodetable.OpcodeHostAbiLibraryLast},
}

// coreImageOpcodesEnabled reports whether set holds an opcode from first to
// last.
func coreImageOpcodesEnabled(set *opcodetable.OpcodeSet, first int, last int) bool {
	for code := first; code <= last; code++ {
		if set.OpcodeSetContains(code) {
			return true
		}
	}
	return false
}

// coreImageWrite writes text to file. A failed write is dropped, as cx
// drops a failed write to stdout.
func coreImageWrite(file *os.File, text coreImageOutputText) {
	if _, err := file.WriteString(string(text)); err != nil {
		return
	}
}

// coreImageClockRead reports whether the image reads the clock. A program that
// does not needs no ring, which takes a quarter of the RAM of a small board.
func coreImageClockRead(image *ir.CxIrImage) bool {
	for index := range image.CxIrImageFunctions {
		for _, instruction := range image.CxIrImageFunctions[index].CxIrFunctionCode {
			if ir.OpcodeClock(instruction.CxIrInstructionOpcode) {
				return true
			}
		}
	}
	return false
}
