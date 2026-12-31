//go:build !nocxos

package core

import (
	// GCREACH: t3-cx-core-ast owns the heap. These handlers allocate nothing on it, see
	// docs/GarbageCollector.md.
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// OpOsCxIrRunExitFon is os.ProgramExitWithCode. It ends the run and never the process.
func OpOsCxIrRunExitFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	prgrm.ProgramRun.CxIrRunTerminal.ScreenRawSet(false)
	prgrm.ProgramExitHalt(inputs[0].I32Get(prgrm))
}
