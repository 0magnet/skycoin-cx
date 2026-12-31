package astbuild

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// CXLineExpressionCurrentMake makes the CXOperationTypeLine marker of the line the parser
// is at, interning its text.
func CXLineExpressionCurrentMake(compileState *CxCompileState) *ast.CXExpression {
	prgrm := compileState.CxCompileStateAst
	return ast.CXLineExpressionMake(prgrm, compileState.CxCompileStateFile, compileState.CxCompileStateLineSourceIndex, prgrm.CXProgramSourceLineIntern(compileState.CxCompileStateLineText))
}
