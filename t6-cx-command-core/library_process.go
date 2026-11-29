//go:build cxcorelibraryprocess

package main

import (
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t5-cx-library-fileopcodes"
)

// coreLibraryCommandRunLinked says that the process library is linked into
// this core.
const coreLibraryCommandRunLinked = true

// The process library is linked into this core, see coreLibraryRegisters.
func init() {
	coreLibraryRegisters = append(coreLibraryRegisters, fileopcodes.LibraryProcessRegister)
}

// coreOpcodeDispatchCommandRun runs an opcode of the process library.
func coreOpcodeDispatchCommandRun(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	return fileopcodes.CommandRunOpcodeDispatch(prgrm, code, inputs, outputs)
}
