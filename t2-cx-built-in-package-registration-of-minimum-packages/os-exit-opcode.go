//go:build !nocxos

package minimumpackages

import (
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap. These handlers allocate nothing on it, see
	// docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// OpOsProgramExitWithCode is os.ProgramExitWithCode. It ends the run and never the process.
func OpOsProgramExitWithCode(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	prgrm.ProgramRun.CxIrRunTerminal.ScreenRawSet(false)
	prgrm.ProgramExitHalt(inputs[0].I32Get(prgrm))
}
