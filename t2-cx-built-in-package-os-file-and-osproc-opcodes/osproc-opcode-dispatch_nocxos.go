//go:build nocxos

package fileopcodes

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// OsprocOpcodeDispatch reports false, the build tags leave out opcodetable.OpcodeGroupOsproc.
func OsprocOpcodeDispatch(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	return false
}
