//go:build !cxcorelibrarynet

package main

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// coreLibraryNetLinked says that the net library is linked into this core.
const coreLibraryNetLinked = false

// coreOpcodeDispatchNet reports false, this core leaves out the net library.
func coreOpcodeDispatchNet(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	return false
}

// coreNetSourceSet does nothing, this core has no net library.
func coreNetSourceSet(prgrm *ast.CXProgram) string {
	return ""
}
