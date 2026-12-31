package opcodes

import (
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap and the GC. This file links library
	// switches and allocates nothing, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// LibraryLink links system library into this binary. The old loop runs its
// functions through dispatch, a switch with the rows of
// constants.LibraryFunctionDefinitionTable (decision D96). A call of one of
// its functions compiles to constants.OpLibraryCall. Only the process
// library is linked this way, the others are opcodes (decision D119). A
// library links once per process, so a run on another goroutine reads a
// table nothing writes again.
func LibraryLink(library int, dispatch ast.LibraryDispatchFunction) {
	if ast.LibraryDispatches[library] != nil {
		return
	}
	ast.LibraryDispatches[library] = dispatch
	ast.NativeNames.NativeNameIndexChanged()
}
