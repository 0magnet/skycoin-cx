//go:build !cxfx

package graphics

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// CxfxOpcodeDispatch reports false, the build tags leave out opcodetable.OpcodeGroupCxfx.
func CxfxOpcodeDispatch(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	return false
}
