//go:build !nocxos

package fileopcodes

import (
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap. The switch hands the operands to the
	// handlers and allocates nothing, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// LibraryOsprocDispatch runs function of the osproc library on its
// operands, the handler of its row of
// opcodetable.LibraryFunctionDefinitionTable, and reports false for a number
// without one (decision D96).
func LibraryOsprocDispatch(prgrm *ast.CXProgram, function int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch function {
	case 1:
		OpOsprocCommandExecuteWithJoinedOutput(prgrm, inputs, outputs)
	default:
		return false
	}
	return true
}
