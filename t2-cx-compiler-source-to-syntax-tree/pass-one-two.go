package parsing

import (
	"bytes"

	partialparsing "github.com/skycoin/skycoin-cx/t2-cx-compiler-declarations-parser" // thin: only CurrentFile, Parse, Program; no depth gain
	fullparsing "github.com/skycoin/skycoin-cx/t2-cx-compiler-function-bodies-parser" // thin: only NewLexer, Parse; the pass two parser, keep
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
)

/*
passone perform cxpartial parsing using partialparsing.y and partialparsing.go
*/
func CxDeclarationsPassExecuteFon(compileState *astbuild.CxCompileState, source string) int {

	parseErrors := partialparsing.CxDeclarationsParseFon(compileState, partialparsing.CXSourceText(source))

	return parseErrors
}

/*
passtwo perform cxparsingcompletor parsing using parsingcompletor.y and full-parser-yacc.go
*/

func CxFullSourcePassExecuteFon(compileState *astbuild.CxCompileState, b *bytes.Buffer) int {

	parseErrors := fullparsing.CxSourceTokensParseFon(fullparsing.LexerNew(compileState, b))

	return parseErrors
}
