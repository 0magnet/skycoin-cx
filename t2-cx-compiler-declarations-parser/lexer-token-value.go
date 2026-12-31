package partialparsing

import (
	"io"
	"strings"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
)

func (yylex CxDeclarationsLexer) Error(e string) {
	compileState := yylex.compileState
	// CompileErrorSyntaxText takes the token as Go text.
	tokenText := ""
	switch {
	case yylex.tok.yys == IDENTIFIER:
		tokenText = string(yylex.tok.identifier)
	case yylex.tok.yys == SEMICOLON && yylex.tok.semicolonNewline:
		tokenText = "\n"
	case yylex.tok.yys == SEMICOLON:
		tokenText = ";"
	}
	text := ast.CompileErrorSyntaxText(e, tokenText)
	if yylex.headerLiteral.lexerHeaderLiteralAfter() {
		unexpected, _, _ := strings.Cut(text, ", expected ")
		text = unexpected + ", composite literal in condition must be parenthesized"
	}
	compileState.CxCompileStateAst.CXProgramCompileErrorAddPosition(ast.CompileErrorCodeSyntax, compileState.CxCompileStatePreliminaryFile, yylex.tok.line, yylex.tok.column, ast.CompileErrorOperands{ast.CompileErrorOperandIntern(compileState.CxCompileStateAst, text)})
	yylex.stop()
}

func (yylex *CxDeclarationsLexer) CxDeclarationsLexerStopFon() {
	yylex.stop()
}

func (yylex *CxDeclarationsLexer) Lex(lval *yySymType) int {
	compileState := yylex.compileState
	if yylex.tok != nil {
		yylex.tokenBeforeLast = yylex.tokenBefore
		yylex.tokenBefore = lexerToken{lexerTokenKind: yylex.tok.yys, lexerTokenLine: yylex.tok.line, lexerTokenColumn: yylex.tok.column}
	}
	yylex.next()
	yylex.headerLiteral.lexerHeaderLiteralNext(yylex.tok.yys, yylex.tokenBefore.lexerTokenKind, yylex.tok.line)
	lval.scancopy(yylex.tok)
	compileState.CxCompileStatePreliminaryLineSourceIndex = lval.line
	compileState.CxCompileStateAst.CXProgramCompileErrorTokenSet(compileState.CxCompileStatePreliminaryFile, lval.line, lval.column)
	return lval.yys
}

func LexerNew(compileState *astbuild.CxCompileState, rdr io.Reader) *CxDeclarationsLexer {
	lx := &CxDeclarationsLexer{compileState: compileState}
	lx.init(rdr, func(l, c int, problem lexerProblemText) {
		compileState.CxCompileStateAst.CXProgramCompileErrorAddPosition(ast.CompileErrorCodeText, compileState.CxCompileStatePreliminaryFile, l, c, ast.CompileErrorOperands{ast.CompileErrorOperandIntern(compileState.CxCompileStateAst, problem)})
	})
	return lx
}

func (lval *yySymType) scancopy(tok *yySymType) {
	lval.argument = tok.argument
	lval.arguments = tok.arguments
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
	lval.identifier = tok.identifier
	lval.importPath = tok.importPath
	lval.semicolonNewline = tok.semicolonNewline
	lval.ui16 = tok.ui16
	lval.ui32 = tok.ui32
	lval.ui64 = tok.ui64
	lval.ui8 = tok.ui8
	lval.yys = tok.yys
}

// varValueRead records the value of var g = value that starts at line and
// column, and returns its index in the values of the lexer. The parser has
// read the token after the value, where the value ends.
func varValueRead(yylex yyLexer, line int, column int) int {
	lexer := yylex.(*CxDeclarationsLexer)
	lexer.varValues = append(lexer.varValues, astbuild.GlobalValue{
		GlobalValueType:        varValueLiteralType(lexer, line, column),
		GlobalValueStartLine:   line,
		GlobalValueStartColumn: column,
		GlobalValueEndLine:     lexer.tok.line,
		GlobalValueEndColumn:   lexer.tok.column,
	})
	return len(lexer.varValues) - 1
}

// varValueLiteralType is the type of the value of var g = value that starts
// at line and column when it is a literal or a negated number literal, and
// types.UNDEFINED otherwise.
func varValueLiteralType(lexer *CxDeclarationsLexer, line int, column int) valuetypes.CxTypeCode {
	last := lexer.tokenBefore
	if last.lexerTokenLine == line && last.lexerTokenColumn == column {
		return varLiteralTokenType(last.lexerTokenKind)
	}
	sign := lexer.tokenBeforeLast
	code := varLiteralTokenType(last.lexerTokenKind)
	if sign.lexerTokenLine == line && sign.lexerTokenColumn == column && (sign.lexerTokenKind == SUB_OP || sign.lexerTokenKind == ADD_OP) && code != valuetypes.CxTypeCodeText && code != valuetypes.CxTypeCodeBool {
		return code
	}
	return valuetypes.CxTypeCodeUndefined
}

// varLiteralTokenType is the type of a literal token, as pass two writes it.
func varLiteralTokenType(kind int) valuetypes.CxTypeCode {
	switch kind {
	case STRING_LITERAL:
		return valuetypes.CxTypeCodeText
	case BOOLEAN_LITERAL:
		return valuetypes.CxTypeCodeBool
	case BYTE_LITERAL:
		return valuetypes.CxTypeCodeI8
	case SHORT_LITERAL:
		return valuetypes.CxTypeCodeI16
	case INT_LITERAL:
		return valuetypes.CxTypeCodeI32
	case LONG_LITERAL:
		return valuetypes.CxTypeCodeI64
	case UNSIGNED_BYTE_LITERAL:
		return valuetypes.CxTypeCodeUi8
	case UNSIGNED_SHORT_LITERAL:
		return valuetypes.CxTypeCodeUi16
	case UNSIGNED_INT_LITERAL:
		return valuetypes.CxTypeCodeUi32
	case UNSIGNED_LONG_LITERAL:
		return valuetypes.CxTypeCodeUi64
	case FLOAT_LITERAL:
		return valuetypes.CxTypeCodeF32
	case DOUBLE_LITERAL:
		return valuetypes.CxTypeCodeF64
	}
	return valuetypes.CxTypeCodeUndefined
}

// varValues returns the values var_values holds the indexes of.
func varValues(yylex yyLexer, indexes []int) []astbuild.GlobalValue {
	lexer := yylex.(*CxDeclarationsLexer)
	globalValues := make([]astbuild.GlobalValue, len(indexes))
	for i, index := range indexes {
		globalValues[i] = lexer.varValues[index]
	}
	return globalValues
}

// varNamesRelease releases the names of a local var spec, which pass one
// does not declare.
func varNamesRelease(compileState *astbuild.CxCompileState, names []*ast.CXArgument) {
	for _, argument := range names {
		compileState.CxCompileStateAst.CXArgBuilderRelease(argument)
	}
}

// compileStateOf returns the state of the compile that yylex reads the source of.
func compileStateOf(yylex yyLexer) *astbuild.CxCompileState {
	return yylex.(*CxDeclarationsLexer).compileState
}
