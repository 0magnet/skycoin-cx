package astbuild

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// importScopedShorthandKey is the expression of a shorthand.
type importScopedShorthandKey struct {
	index     int
	operation ast.CXOperationType
}
