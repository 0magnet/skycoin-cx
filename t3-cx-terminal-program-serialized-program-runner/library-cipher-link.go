//go:build cxcorelibrarycipher

package main

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	cipher "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-cipher-opcodes"
)

// coreLibraryCipherLinked says that the cipher library is linked into this
// core.
const coreLibraryCipherLinked = true

// The cipher library is linked into this core, see coreLibraryRegisters.
func init() {
	coreLibraryRegisters = append(coreLibraryRegisters, cipher.PackageRegister)
}

// coreOpcodeDispatchCipher runs an opcode of the cipher library.
func coreOpcodeDispatchCipher(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	return cipher.CipherOpcodeDispatch(prgrm, code, inputs, outputs)
}
