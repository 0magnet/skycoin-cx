//go:build !cxcorelibraryosproc

package main

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// coreLibraryOsprocLinked says that the osproc library is linked into this
// core.
const coreLibraryOsprocLinked = false

// coreOpcodeDispatchOsproc reports false, this core leaves out the osproc
// library.
func coreOpcodeDispatchOsproc(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	return false
}
