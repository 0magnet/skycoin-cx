//go:build !cxcorelibraryprocess

package main

import (
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// coreLibraryCommandRunLinked says that the process library is linked into
// this core.
const coreLibraryCommandRunLinked = false

// coreOpcodeDispatchCommandRun reports false, this core leaves out the process
// library.
func coreOpcodeDispatchCommandRun(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	return false
}
