package astbuild

import (
	"strconv"

	stringpool "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-names-stored-once"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// temporaryVariableNameGenerate interns the name prefix_N of the next temporary
// variable in the string pool of prgrm.
func temporaryVariableNameGenerate(compileState *CxCompileState, prefix ast.CXNameText) stringpool.StringGid {
	prgrm := compileState.CxCompileStateAst
	var buf [64]byte
	temporaryName := append(buf[:0], prefix...)
	temporaryName = append(temporaryName, '_')
	temporaryName = strconv.AppendInt(temporaryName, int64(compileState.CxCompileStateTemporaryVariableCount), 10)
	compileState.CxCompileStateTemporaryVariableCount++

	return prgrm.CxIrState.StringPool.StringPoolIntern(temporaryName)
}
