//go:build cxcorelibraryosproc

package main

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	fileopcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-os-file-and-osproc-opcodes"
)

// coreLibraryOsprocLinked says that the osproc library is linked into this
// core.
const coreLibraryOsprocLinked = true

// The osproc library is linked into this core, see coreLibraryRegisters.
func init() {
	coreLibraryRegisters = append(coreLibraryRegisters, fileopcodes.LibraryOsprocRegister)
}

// coreOpcodeDispatchOsproc runs an opcode of the osproc library.
func coreOpcodeDispatchOsproc(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	return fileopcodes.OsprocOpcodeDispatch(prgrm, code, inputs, outputs)
}
