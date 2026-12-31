package fullparsing

import (
	"bytes"
	"io"

	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"

	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
)

func (yylex CxSourceLexer) Error(msg string) {
	compileState := yylex.compileState
	yylex.stop()
	tokenText := ""
	if yylex.tok.yys == IDENTIFIER || yylex.tok.yys == SEMICOLON {
		tokenText = yylex.tok.tok
	}
	compileState.CxCompileStateAst.CXProgramCompileErrorAddPosition(ast.CompileErrorCodeSyntax, compileState.CxCompileStateFile, yylex.tok.line, yylex.tok.column, ast.CompileErrorOperands{ast.CompileErrorOperandIntern(compileState.CxCompileStateAst, ast.CompileErrorSyntaxText(msg, tokenText))})
}

func (yylex *CxSourceLexer) Lex(lval *yySymType) int {
	compileState := yylex.compileState
	yylex.next()
	lval.scancopy(yylex.tok)
	compileState.CxCompileStateLineSourceIndex = lval.line
	compileState.CxCompileStateLineText = lval.lineText
	compileState.CxCompileStateAst.CXProgramCompileErrorTokenSet(compileState.CxCompileStateFile, lval.line, lval.column)
	return lval.yys
}

func (yylex *CxSourceLexer) LexPrint(lval *yySymType) (int, int) {
	compileState := yylex.compileState
	yylex.next()
	lval.scancopy(yylex.tok)
	compileState.CxCompileStateLineSourceIndex = lval.line
	compileState.CxCompileStateLineText = lval.lineText
	compileState.CxCompileStateAst.CXProgramCompileErrorTokenSet(compileState.CxCompileStateFile, lval.line, lval.column)

	return lval.yys, lval.line
}

func (yylex *CxSourceLexer) CxSourceLexerTokenTakeFon() int {
	yylex.next()
	//fmt.Println(TokenName(yylex.tok.yys))
	return yylex.tok.yys
}

/* func (yylex *Lexer) Stop() {

	yylex.stop() //bug???? # https://github.com/skycoin/cx/issues/529
 }
*/

func LexerNew(compileState *astbuild.CxCompileState, rdr io.Reader) *CxSourceLexer {
	lx := &CxSourceLexer{compileState: compileState}
	lx.init(rdr, func(l, c int, msg string) {
		compileState.CxCompileStateAst.CXProgramCompileErrorAddPosition(ast.CompileErrorCodeText, compileState.CxCompileStateFile, l, c, ast.CompileErrorOperands{ast.CompileErrorOperandIntern(compileState.CxCompileStateAst, msg)})
	})
	return lx
}

func (lval *yySymType) scancopy(tok *yySymType) {
	lval.ReturnExpressions = tok.ReturnExpressions
	lval.SelectStatement = tok.SelectStatement
	lval.SelectStatements = tok.SelectStatements
	lval.argument = tok.argument
	lval.arguments = tok.arguments
	lval.arrayArguments = tok.arrayArguments
	lval.bool = tok.bool
	lval.expression = tok.expression
	lval.expressions = tok.expressions
	lval.f32 = tok.f32
	lval.f64 = tok.f64
	lval.i = tok.i
	lval.i16 = tok.i16
	lval.i32 = tok.i32
	lval.i64 = tok.i64
	lval.i8 = tok.i8
	lval.ints = tok.ints
	lval.line = tok.line
	lval.column = tok.column
	lval.lineText = tok.lineText
	lval.tok = tok.tok
	lval.ui16 = tok.ui16
	lval.ui32 = tok.ui32
	lval.ui64 = tok.ui64
	lval.ui8 = tok.ui8
	lval.yys = tok.yys
}

// ExpressionIdentifiersReadFof returns the names of the expression text that can name a
// global or a function, alone or as a member of a package. The second name
// after a period is a field, and a name before a colon is a key of a literal.
func ExpressionIdentifiersReadFof(compileState *astbuild.CxCompileState, text string) []IdentifierReference {
	lexer := LexerNew(compileState, bytes.NewBufferString(text))
	var references []IdentifierReference
	var pending, qualifier ast.CXNameText
	previous := 0
	for {
		kind := lexer.CxSourceLexerTokenTakeFon()
		if pending != "" && kind != COLON {
			references = append(references, IdentifierReference{IdentifierReferenceName: pending})
		}
		if kind != PERIOD && kind != IDENTIFIER {
			qualifier = ""
		}
		if kind <= 0 {
			return references
		}
		if kind == IDENTIFIER {
			if previous != PERIOD {
				pending = ast.CXNameText(lexer.tok.tok)
				qualifier = pending
				previous = kind
				continue
			}
			if qualifier != "" {
				references = append(references, IdentifierReference{IdentifierReferenceQualifier: qualifier, IdentifierReferenceName: ast.CXNameText(lexer.tok.tok)})
			}
			qualifier = ""
		}
		pending = ""
		previous = kind
	}
}

// compileStateOf returns the state of the compile that yylex reads the source of.
func compileStateOf(yylex yyLexer) *astbuild.CxCompileState {
	return yylex.(*CxSourceLexer).compileState
}
