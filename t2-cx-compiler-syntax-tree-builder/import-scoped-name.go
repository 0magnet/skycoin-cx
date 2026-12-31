package astbuild

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// ImportScopedName is one name of import (a, b) "pkg", at its position.
type ImportScopedName struct {
	ImportScopedNameText ast.CXNameText
	Line                 int
	Column               int
}
