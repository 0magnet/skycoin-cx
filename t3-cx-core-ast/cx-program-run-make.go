package ast

// CXProgramCompileEndFon ends the compile of prgrm. It gives the managers their
// last size and freezes the names. A run changes neither, so runs share them.
func (prgrm *CXProgram) CXProgramCompileEndFon() {
	if prgrm.CxIrState.StringPool.StringPoolFrozen {
		return
	}
	prgrm.CxIrState.CxIrStateMngGrowBoundary(prgrm.ProgramStderrWriterOf())
	prgrm.CxIrState.StringPool.StringPoolFreeze()
}

// CXProgramRunMakeFon ends the compile of compiled and returns a run of it with
// a memory, stack, heap and call stack of its own. The host of compiled is not
// copied. Until step 4 of the split a run is a CXProgram, see docs/ObjectModel.md.
func CXProgramRunMakeFon(compiled *CXProgram) *CXProgram {
	compiled.CXProgramCompileEndFon()
	return &CXProgram{
		Stack: compiled.Stack,
		Data:  compiled.Data,
		Heap: HeapSegmentStruct{
			SizeBytes: compiled.Heap.SizeBytes,
			StartsAt:  compiled.Heap.StartsAt,
			Pointer:   compiled.Heap.Pointer,
			Max:       compiled.Heap.Max,
		},
		Packages:             compiled.Packages,
		ProgramInput:         compiled.ProgramInput,
		ProgramMemoryInitial: compiled.ProgramMemoryInitial,
		ProgramRun: CxIrRun{
			CxIrRunCallStack:    append([]CXCall(nil), compiled.ProgramRun.CxIrRunCallStack...),
			CxIrRunCallStackTop: compiled.ProgramRun.CxIrRunCallStackTop,
			CxIrRunHalted:       compiled.ProgramRun.CxIrRunHalted,
			CxIrRunOsprocRun:    compiled.ProgramRun.CxIrRunOsprocRun,
		},
		Version:                          compiled.Version,
		ProgramLibrariesUsed:             compiled.ProgramLibrariesUsed,
		ProgramLibrariesEnabled:          compiled.ProgramLibrariesEnabled,
		ProgramOperationsEnabled:         compiled.ProgramOperationsEnabled,
		ProgramOutputMode:                compiled.ProgramOutputMode,
		CompileErrorPrint:                compiled.CompileErrorPrint,
		ProgramHeapSizeInitialBytes:      compiled.ProgramHeapSizeInitialBytes,
		ProgramHeapFreeRatioMinimum:      compiled.ProgramHeapFreeRatioMinimum,
		ProgramHeapFreeRatioMaximum:      compiled.ProgramHeapFreeRatioMaximum,
		ProgramExtensionFunctionUsed:     compiled.ProgramExtensionFunctionUsed,
		ProgramExtensionTurnNeeded:       compiled.ProgramExtensionTurnNeeded,
		ProgramExtensionLibrariesEnabled: compiled.ProgramExtensionLibrariesEnabled,
		ProgramDebugGoStack:              compiled.ProgramDebugGoStack,
		ProgramSourcePath:                compiled.ProgramSourcePath,
		CurrentPackage:                   compiled.CurrentPackage,
		CXAtomicOps:                      compiled.CXAtomicOps,
		CXPackages:                       compiled.CXPackages,
		CXStructs:                        compiled.CXStructs,
		CxIrState:                        compiled.CxIrState,
		SysInitExpressions:               compiled.SysInitExpressions,
		ImportPositions:                  compiled.ImportPositions,
		ImportScoped:                     compiled.ImportScoped,
	}
}
