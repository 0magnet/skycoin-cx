package llvm

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// CxIrLlvmModuleOptions holds what the emitted code prints and returns, which the caller
// takes from the vm and its printer so a native run prints what vm prints.
type CxIrLlvmModuleOptions struct {
	// CxIrLlvmModuleOptionsStopExitCodes is the exit code of each stop, as vm.CxIrRunStopExitCodes.
	CxIrLlvmModuleOptionsStopExitCodes [CxIrLlvmModuleRunStopCodeCount]int32
	// CxIrLlvmModuleOptionsStopLineTexts is the first line vm prints for each stop, without the
	// error header, as printer.VmErrorPrint writes it.
	CxIrLlvmModuleOptionsStopLineTexts [CxIrLlvmModuleRunStopCodeCount]CxIrLlvmModuleRunStopLineText
	// CxIrLlvmModuleOptionsAssertFailureExitCode is the exit code after a failed test.
	CxIrLlvmModuleOptionsAssertFailureExitCode int32
	// CxIrLlvmModuleOptionsFallbackOnly calls the runtime function of every scalar opcode, also
	// of one with a template, to check the two against each other.
	CxIrLlvmModuleOptionsFallbackOnly bool
	// CxIrLlvmModuleOptionsDebugMetadata adds DWARF debug information: a subprogram per function, the
	// source line of each instruction, and the name and type of each
	// variable kept in an alloca.
	CxIrLlvmModuleOptionsDebugMetadata bool
	// CxIrLlvmModuleOptionsRefusalLineText, when set, is the line main prints before it ends with
	// CxIrLlvmModuleOptionsRefusalExitCode, without running the program: the loader of cx refuses a
	// program that uses a system library its run does not enable (D119).
	CxIrLlvmModuleOptionsRefusalLineText valuetypes.RuntimeErrorLineText
	CxIrLlvmModuleOptionsRefusalExitCode int32
	// CxIrLlvmModuleOptionsMainFunctionName names the function that runs the program, main when it is
	// empty. A TinyGo program, which has its own main, calls it by this name.
	CxIrLlvmModuleOptionsMainFunctionName CxIrLlvmModuleMainFunctionName
	// CxIrLlvmModuleOptionsStackSizeInBytes is the native stack a recursive program may use below the
	// frame of its entry. 0 leaves it to the runtime, see cx_rt_stack_start.
	CxIrLlvmModuleOptionsStackSizeInBytes uint64
	// CxIrLlvmModuleOptionsStackOverflowCheck makes a function in or reaching a cycle of calls check the
	// native stack pointer at entry (D143). Off by default, requirement 14.
	CxIrLlvmModuleOptionsStackOverflowCheck bool
}
