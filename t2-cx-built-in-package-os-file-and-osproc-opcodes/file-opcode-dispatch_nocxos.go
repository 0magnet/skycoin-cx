//go:build nocxos

package fileopcodes

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// FileOpcodeDispatch reports false, the build tags leave out opcodetable.OpcodeGroupFile.
func FileOpcodeDispatch(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	return false
}
