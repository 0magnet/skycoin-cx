package parsing

import (
	"bytes"

	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	"github.com/skycoin/skycoin-cx/t5-cx-compiler-fullparsing"    // thin: only NewLexer, Parse; the pass two parser, keep
	"github.com/skycoin/skycoin-cx/t5-cx-compiler-partialparsing" // thin: only CurrentFile, Parse, Program; no depth gain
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
