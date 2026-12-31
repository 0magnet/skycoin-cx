package astbuild

import (
	"math"

	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// DefineNewScope marks the first and last non CXOperationTypeLine expressions of a block
// as the start and end of a scope. Nested blocks may share an expression.
func DefineNewScope(compileState *CxCompileState, exprs []ast.CXExpression) {
	first, last := -1, -1
	for i := range exprs {
		if exprs[i].Type != ast.CXOperationTypeLine {
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	if first < 0 {
		return
	}
	if exprs[first].ExpressionScopeOpenCount == math.MaxUint8 || exprs[last].ExpressionScopeCloseCount == math.MaxUint8 {
		CompileErrorStatementAdd(compileState, "more than 255 blocks open at one statement")
		return
	}
	exprs[first].ExpressionScopeOpenCount++
	exprs[last].ExpressionScopeCloseCount++
}
