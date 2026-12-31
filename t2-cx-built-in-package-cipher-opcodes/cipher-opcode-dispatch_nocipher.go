//go:build nocipher

package cipher

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// CipherOpcodeDispatch reports false, the build tags leave out opcodetable.OpcodeGroupCipher.
func CipherOpcodeDispatch(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	return false
}
