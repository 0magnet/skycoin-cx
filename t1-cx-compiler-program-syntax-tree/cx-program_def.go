package ast

import (
	hostpath "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-validated-host-paths"
	output "github.com/skycoin/skycoin-cx/t0-cx-runtime-program-output-writer"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	stringpool "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-names-stored-once"
)

// CXProgram is used to represent a full CX program.
//
// It is the root data structure for the declarations of all functions,
// variables and data structures.
type CXProgram struct {
	// Metadata
	//Remove Path //moved to cx/globals
	//Path string // Path to the CX project in the filesystem

	Stack StackSegmentStruct
	Data  DataSegmentStruct
	Heap  HeapSegmentStruct

	// Contents
	Packages map[stringpool.StringGid]CXPackageIndex // Packages in a CX program

	// Runtime information
	ProgramInput []CXArgumentIndex // OS input arguments
	//ProgramOutput []*CXArgument // outputs to the OS
	Memory []byte // The memory of the run, nil before it.

	// ProgramMemoryInitial is what the compile wrote for the memory of each run.
	ProgramMemoryInitial ProgramMemoryInitial

	// ProgramRun is the run of the program, see CXProgramRunMakeFon.
	ProgramRun CxIrRun

	Version int64 // Language version, opcodetable.LanguageVersionCurrent when built.

	// ProgramLibrariesUsed marks, by library number, the system libraries the
	// program calls. ProgramLibrariesEnabled marks the ones this run may call,
	// set from --enable, see constants.LibraryPolicyEnabledWhenImported.
	ProgramLibrariesUsed    [opcodetable.LibraryCount]bool
	ProgramLibrariesEnabled [opcodetable.LibraryCount]bool
	// ProgramOperationsEnabled holds the library opcodes this run may call,
	// those --enable names one by one and, once loaded, every opcode of an
	// enabled library (decision D119).
	ProgramOperationsEnabled opcodetable.OpcodeSet
	// ProgramOutputMode is how the prints of a vm run reach the terminal, set
	// from --output-mode and stored in a built program (decision D142).
	ProgramOutputMode output.CxIrRunOutputMode

	// CompileErrorPrint prints the compile errors in CxIrState that are not
	// printed yet. The printer package sets it, see #413.
	CompileErrorPrint func(prgrm *CXProgram)

	// ProgramHeapSizeInitialBytes, ProgramHeapFreeRatioMinimum and
	// ProgramHeapFreeRatioMaximum size the heap of this run, so two programs in
	// one process keep their own. CxAstWithoutPackagesMakeFof copies them from opcodetable.
	ProgramHeapSizeInitialBytes valuetypes.CxMemoryAddress
	ProgramHeapFreeRatioMinimum float32
	ProgramHeapFreeRatioMaximum float32

	// ProgramExtensionFunctionUsed records that the program calls a function
	// of a registered library.
	ProgramExtensionFunctionUsed bool

	// ProgramExtensionTurnNeeded records that the program calls a function of a
	// registered library whose state belongs to the process, so it takes turns
	// with the other such programs.
	ProgramExtensionTurnNeeded bool

	// ProgramExtensionLibrariesEnabled marks the registered libraries this run
	// may call, by row of ExtensionLibraries, see
	// ProgramExtensionLibrariesCopy.
	ProgramExtensionLibrariesEnabled []bool

	// ProgramDebugGoStack prints the Go stack of a runtime error, set by cx
	// --debug-go-stack. Never serialized.
	ProgramDebugGoStack bool

	// ProgramSourcePath is the directory imports resolve under, $CXPATH/src.
	// The cx command sets it, and the zero value is /src. Compiler only, never
	// serialized.
	ProgramSourcePath hostpath.HostPath

	// Used by the REPL and cxgo
	CurrentPackage CXPackageIndex // Represents the currently active package in the REPL or when parsing a CX file.

	// For new CX AST arrays
	// VIOLATION VMSIZE-030: arenas the run reads every step, #418.
	CXAtomicOps []CXAtomicOperator
	CXPackages  []CXPackage
	CXStructs   []CXStruct
	// Then reference the package of function by CxFunction id

	// CxIrState owns this program's IR objects. The program reaches it here until
	// phase 5 of CXProgram passes the state itself, see docs/ObjectModel.md.
	// VIOLATION VMSIZE-031: the managers whose slices the run reads for every operand, #418.
	CxIrState *CxIrState

	// For Initializers
	// OBJMODEL: []CXExpressionGid or CXExpressionGid, phase 5 #347.
	// Now objects held by value, site S0187.
	SysInitExpressions []CXExpression

	// ImportPositions is where each package imports another, for the shadowing
	// errors of #486. Compiler only, never serialized.
	ImportPositions map[CXProgramImportKey]CXProgramImportPosition

	// ImportScoped holds the imports into scope, import . "pkg" and the
	// others of #487. Compiler only, never serialized.
	ImportScoped []CXProgramImportScoped
}
