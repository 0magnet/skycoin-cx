//go:build !nocxos

package minimumpackages

import (
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap. The switch hands the operands to the
	// handlers and allocates nothing, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// coreOpcodeDispatchOsCore runs the opcode code of opcodetable.OpcodeGroupOsWithoutFiles on its operands
// and reports false for any other opcode.
func coreOpcodeDispatchOsCore(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch code {
	case 135:
		OpTimeClockMonotonicWaitMilliseconds(prgrm, inputs, outputs)
	case 136:
		OpTimeClockWallReadMillisecondsSince1970(prgrm, inputs, outputs)
	case 137:
		OpTimeClockWallReadNanosecondsSince1970(prgrm, inputs, outputs)
	case 190:
		OpOsProgramExitWithCode(prgrm, inputs, outputs)
	default:
		return false
	}
	return true
}
