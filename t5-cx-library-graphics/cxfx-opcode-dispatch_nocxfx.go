//go:build !cxfx

package graphics

import (
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// CxfxOpcodeDispatch reports false, the build tags leave out opcodetable.OpcodeGroupCxfx.
func CxfxOpcodeDispatch(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	return false
}
