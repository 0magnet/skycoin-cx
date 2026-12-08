//go:build notcell

package tcellopcodes

import "github.com/skycoin/skycoin-cx/t3-cx-core-ast"

// PackageRegister adds nothing, the notcell tag leaves the tcell library out.
func PackageRegister(prgrm *ast.CXProgram) {}

// ScreenClose does nothing, no screen opens without the tcell library.
func ScreenClose() {}
