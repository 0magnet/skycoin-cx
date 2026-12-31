package astbuild

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// LiteralElement is one element of an array or slice literal. An elided
// element, `{1, 2}` or `{x: 1}`, takes its type from the enclosing literal.
type LiteralElement struct {
	Expressions []ast.CXExpression
	Elements    []LiteralElement
	Fields      []ast.CXExpression
	Elided      bool
	Keyed       bool
	Line        int
	Column      int
}
