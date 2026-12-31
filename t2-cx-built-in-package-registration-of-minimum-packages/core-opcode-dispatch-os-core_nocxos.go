//go:build nocxos

package minimumpackages

import (
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap. The switch hands the operands to the
	// handlers and allocates nothing, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// coreOpcodeDispatchOsCore reports false, the build tags leave out opcodetable.OpcodeGroupOsWithoutFiles.
func coreOpcodeDispatchOsCore(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	return false
}
