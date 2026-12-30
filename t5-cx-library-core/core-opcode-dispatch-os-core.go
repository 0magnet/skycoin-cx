//go:build !nocxos

package core

import (
	// GCREACH: t3-cx-core-ast owns the heap. The switch hands the operands to the
	// handlers and allocates nothing, see docs/GarbageCollector.md.
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	osopcodes "github.com/skycoin/skycoin-cx/t4-cx-library-osopcodes"
)

// coreOpcodeDispatchOsCore runs the opcode code of opcodetable.OpcodeGroupOsWithoutFiles on its operands
// and reports false for any other opcode.
func coreOpcodeDispatchOsCore(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch code {
	case 135:
		osopcodes.OpTimeClockMonotonicMillisecondsWaitFon(prgrm, inputs, outputs)
	case 136:
		osopcodes.OpTimeUnixTimeInMillisecondsReadFof(prgrm, inputs, outputs)
	case 137:
		osopcodes.OpTimeUnixTimeInNanosecondsReadFof(prgrm, inputs, outputs)
	case 190:
		osopcodes.OpOsCxIrRunExitFon(prgrm, inputs, outputs)
	default:
		return false
	}
	return true
}
