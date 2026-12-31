//go:build noregexp

package minimumpackages

import (
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap. The switch hands the operands to the
	// handlers and allocates nothing, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// coreOpcodeDispatchRegexp reports false, the build tags leave out opcodetable.OpcodeGroupRegexp.
func coreOpcodeDispatchRegexp(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	return false
}
