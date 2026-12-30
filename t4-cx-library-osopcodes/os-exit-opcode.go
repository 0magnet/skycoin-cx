//go:build !nocxos

package osopcodes

import (
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// OpOsCxIrRunExitFon is os.ProgramExitWithCode. It ends the run and never the process.
func OpOsCxIrRunExitFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	prgrm.ProgramRun.CxIrRunTerminal.ScreenRawSet(false)
	prgrm.ProgramExitHalt(inputs[0].I32Get(prgrm))
}
