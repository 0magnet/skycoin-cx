package parsing

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// compileTimeIfConstKey is the package and the name of a const a condition
// may read.
type compileTimeIfConstKey struct {
	constKeyPackageName ast.CXNameText
	constKeyConstName   ast.CXNameText
}
