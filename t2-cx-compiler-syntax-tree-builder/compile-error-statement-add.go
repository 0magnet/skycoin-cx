package astbuild

import (
	"bytes"

	stringpool "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-names-stored-once"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// StripNameNumber returns name without the n: prefix SymbolTableSymbolAddFon gives
// a local variable.
func StripNameNumber(prgrm *ast.CXProgram, localName stringpool.StringGid) stringpool.StringGid {
	text := prgrm.CXProgramNameBytes(localName)
	index := bytes.IndexByte(text, ':')
	if index == -1 {
		return localName
	}

	return prgrm.CxIrState.StringPool.StringPoolIntern(text[index+1:])
}

// CompileErrorStatementAdd records a compile error at the line the compiler is
// at, for source it cannot build the AST of. These places used to panic. An
// error already recorded on the line is the cause, so no second one is added.
func CompileErrorStatementAdd(compileState *CxCompileState, reason ast.CompileErrorDescriptionText) {
	prgrm := compileState.CxCompileStateAst
	records := prgrm.CxIrState.CompileErrorList.CompileErrorListRecords
	if last := len(records) - 1; last >= 0 && records[last].CompileErrorRecordFile == compileState.CxCompileStateFile && records[last].CompileErrorRecordLine == compileState.CxCompileStateLineSourceIndex && !ast.CompileErrorCodeWarning(records[last].CompileErrorRecordCode) {
		prgrm.CxIrState.CompileErrorList.CompileErrorListFailed = true
		return
	}
	prgrm.CXProgramCompileErrorAdd(ast.CompileErrorCodeText, compileState.CxCompileStateFile, compileState.CxCompileStateLineSourceIndex, ast.CompileErrorOperands{ast.CompileErrorOperandIntern(prgrm, "cannot compile this statement: "+reason)})
}

// CompileErrorStatementFailureAdd is CompileErrorStatementAdd with the text
// of failure as the reason.
func CompileErrorStatementFailureAdd(compileState *CxCompileState, failure error) {
	CompileErrorStatementAdd(compileState, ast.CompileErrorDescriptionText(failure.Error()))
}
