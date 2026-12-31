//go:build cxcorelibraryfile

package main

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	fileopcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-os-file-and-osproc-opcodes"
)

// coreLibraryFileLinked says that the file library is linked into this core.
const coreLibraryFileLinked = true

// coreOpcodeDispatchFile runs an opcode of the file library.
func coreOpcodeDispatchFile(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	return fileopcodes.FileOpcodeDispatch(prgrm, code, inputs, outputs)
}
