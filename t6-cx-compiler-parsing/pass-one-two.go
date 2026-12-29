package parsing

import (
	"bytes"

	"github.com/skycoin/skycoin-cx/t5-cx-compiler-fullparsing"    // thin: only NewLexer, Parse; the pass two parser, keep
	"github.com/skycoin/skycoin-cx/t5-cx-compiler-partialparsing" // thin: only CurrentFile, Parse, Program; no depth gain
)

/*
passone perform cxpartial parsing using partialparsing.y and partialparsing.go
*/
func CxDeclarationsPassExecuteFon(source string) int {

	parseErrors := partialparsing.CxDeclarationsParseFon(partialparsing.CXSourceText(source))

	return parseErrors
}

/*
passtwo perform cxparsingcompletor parsing using parsingcompletor.y and full-parser-yacc.go
*/

func CxFullSourcePassExecuteFon(b *bytes.Buffer) int {

	parseErrors := fullparsing.CxSourceTokensParseFon(fullparsing.LexerNew(b))

	return parseErrors
}
