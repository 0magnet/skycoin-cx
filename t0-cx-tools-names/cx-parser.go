package main

import (
	"strings"
)

// CXParser walks the tokens of one CX file and records declared names. CX
// has no visibility rule, every package level name can be used from an
// importing package, so all of them are recorded as exported.
type CXParser struct {
	CxParserTokens     []CXToken
	CxParserPosition   int
	CxParserRepository NameRepositoryName
	CxParserFile       NameFilePathText
	CxParserPackage    NamePackageName
	CxParserTestFile   bool
	CxParserRows       []NameRow
}

// CxParserTokenAheadReadFof returns the token offset places ahead, or an end token.
func (p *CXParser) CxParserTokenAheadReadFof(offset int) CXToken {
	if p.CxParserPosition+offset >= len(p.CxParserTokens) {
		return CXToken{CxTokenTypeCode: CXTokenEnd}
	}
	return p.CxParserTokens[p.CxParserPosition+offset]
}

// CxParserTokenTakeFon consumes and returns the current token.
func (p *CXParser) CxParserTokenTakeFon() CXToken {
	token := p.CxParserTokenAheadReadFof(0)
	if token.CxTokenTypeCode != CXTokenEnd {
		p.CxParserPosition++
	}
	return token
}

// GoCollectorNameAddFon records a name at a token.
func (p *CXParser) CxParserNameAddFon(token CXToken, kind NameDeclarationTypeName, parent NameParentText, exported bool) {
	if token.CxTokenText == "_" || token.CxTokenText == "" {
		return
	}
	p.CxParserRows = append(p.CxParserRows, NameRow{NameRowRepository: p.CxParserRepository, NameRowLanguage: NameLanguageCX, NameRowPackage: p.CxParserPackage, NameRowFile: p.CxParserFile, NameRowLine: token.CxTokenLine, NameRowColumn: token.CxTokenColumn, NameRowDeclaredName: NameDeclaredIdentifier(token.CxTokenText), NameRowDeclarationType: kind, NameRowParent: parent, NameRowExported: exported, NameRowTestFile: p.CxParserTestFile})
}

// SkipStatement consumes tokens up to and including the next semicolon at
// nesting depth zero. It stops before an unmatched closing bracket.
func (p *CXParser) SkipStatement() {
	depth := 0
	for {
		token := p.CxParserTokenAheadReadFof(0)
		switch {
		case token.CxTokenTypeCode == CXTokenEnd:
			return
		case token.CxTokenTypeCode == CXTokenSemicolon && depth == 0:
			p.CxParserTokenTakeFon()
			return
		case token.CxTokenText == "(" || token.CxTokenText == "[" || token.CxTokenText == "{":
			depth++
		case token.CxTokenText == ")" || token.CxTokenText == "]" || token.CxTokenText == "}":
			if depth == 0 {
				return
			}
			depth--
		}
		p.CxParserTokenTakeFon()
	}
}

// FileParse records the package level declarations of the file.
func (p *CXParser) FileParse() {
	for p.CxParserTokenAheadReadFof(0).CxTokenTypeCode != CXTokenEnd {
		token := p.CxParserTokenAheadReadFof(0)
		switch {
		case token.CxTokenTypeCode == CXTokenIdent && token.CxTokenText == "package":
			p.CxParserTokenTakeFon()
			if p.CxParserTokenAheadReadFof(0).CxTokenTypeCode == CXTokenIdent {
				p.CxParserPackage = NamePackageName(p.CxParserTokenAheadReadFof(0).CxTokenText)
				p.CxParserNameAddFon(p.CxParserTokenTakeFon(), "package", "", false)
			}
			p.SkipStatement()
		case token.CxTokenTypeCode == CXTokenIdent && token.CxTokenText == "import":
			p.CxParserTokenTakeFon()
			p.ImportParse()
		case token.CxTokenTypeCode == CXTokenIdent && token.CxTokenText == "type":
			p.TypeParse("")
		case token.CxTokenTypeCode == CXTokenIdent && token.CxTokenText == "func":
			p.FuncParse()
		case token.CxTokenTypeCode == CXTokenIdent && token.CxTokenText == "var":
			p.VarParse("global_variable", "")
		case token.CxTokenTypeCode == CXTokenIdent && token.CxTokenText == "const":
			p.VarParse("constant", "")
		case token.CxTokenText == ")" || token.CxTokenText == "]" || token.CxTokenText == "}":
			p.CxParserTokenTakeFon()
		default:
			p.SkipStatement()
		}
	}
}

// ImportParse records one import path or a parenthesized group of them.
func (p *CXParser) ImportParse() {
	if p.CxParserTokenAheadReadFof(0).CxTokenText != "(" {
		if p.CxParserTokenAheadReadFof(0).CxTokenTypeCode == CXTokenString {
			p.ImportAdd(p.CxParserTokenTakeFon())
		}
		p.SkipStatement()
		return
	}
	p.CxParserTokenTakeFon()
	for p.CxParserTokenAheadReadFof(0).CxTokenTypeCode != CXTokenEnd && p.CxParserTokenAheadReadFof(0).CxTokenText != ")" {
		if p.CxParserTokenAheadReadFof(0).CxTokenTypeCode == CXTokenString {
			p.ImportAdd(p.CxParserTokenAheadReadFof(0))
		}
		p.CxParserTokenTakeFon()
	}
	p.CxParserTokenTakeFon()
	p.SkipStatement()
}

// ImportAdd records an import path without its quotes.
func (p *CXParser) ImportAdd(token CXToken) {
	token.CxTokenText = CXTokenText(strings.Trim(string(token.CxTokenText), "\"`"))
	p.CxParserNameAddFon(token, "import", "", false)
}

// TypeParse records a type declaration and its fields. parent is the
// enclosing function, empty at package level.
func (p *CXParser) TypeParse(parent NameParentText) {
	p.CxParserTokenTakeFon()
	if p.CxParserTokenAheadReadFof(0).CxTokenTypeCode != CXTokenIdent {
		p.SkipStatement()
		return
	}
	identifierToken := p.CxParserTokenTakeFon()
	owner := NameParentText(identifierToken.CxTokenText)
	if parent != "" {
		owner = parent + "." + owner
	}
	switch p.CxParserTokenAheadReadFof(0).CxTokenText {
	case "struct":
		p.CxParserNameAddFon(identifierToken, "struct", parent, parent == "")
		p.CxParserTokenTakeFon()
		if p.CxParserTokenAheadReadFof(0).CxTokenText == "{" {
			p.StructFieldsParse(owner, parent == "")
		}
	case "interface":
		p.CxParserNameAddFon(identifierToken, "interface", parent, parent == "")
	default:
		p.CxParserNameAddFon(identifierToken, "type", parent, parent == "")
	}
	p.SkipStatement()
}

// StructFieldsParse records the fields of a struct body, consuming its
// braces. A line with a lone identifier is an embedded type.
func (p *CXParser) StructFieldsParse(owner NameParentText, exported bool) {
	p.CxParserTokenTakeFon()
	for p.CxParserTokenAheadReadFof(0).CxTokenTypeCode != CXTokenEnd && p.CxParserTokenAheadReadFof(0).CxTokenText != "}" {
		if p.CxParserTokenAheadReadFof(0).CxTokenTypeCode == CXTokenSemicolon {
			p.CxParserTokenTakeFon()
			continue
		}
		names := p.IdentListParse()
		next := p.CxParserTokenAheadReadFof(0)
		if len(names) == 1 && (next.CxTokenTypeCode == CXTokenSemicolon || next.CxTokenText == "}") {
			p.CxParserNameAddFon(names[0], "embedded_field", owner, exported)
		} else {
			for _, identifierToken := range names {
				p.CxParserNameAddFon(identifierToken, "field", owner, exported)
			}
		}
		if len(names) == 0 && next.CxTokenTypeCode != CXTokenSemicolon {
			p.CxParserTokenTakeFon()
		}
		p.SkipStatement()
	}
	p.CxParserTokenTakeFon()
}

// IdentListParse consumes identifiers separated by commas.
func (p *CXParser) IdentListParse() []CXToken {
	var names []CXToken
	for p.CxParserTokenAheadReadFof(0).CxTokenTypeCode == CXTokenIdent {
		names = append(names, p.CxParserTokenTakeFon())
		if p.CxParserTokenAheadReadFof(0).CxTokenText != "," || p.CxParserTokenAheadReadFof(1).CxTokenTypeCode != CXTokenIdent {
			break
		}
		p.CxParserTokenTakeFon()
	}
	return names
}

// VarParse records a var or const declaration, single or grouped.
func (p *CXParser) VarParse(kind NameDeclarationTypeName, parent NameParentText) {
	p.CxParserTokenTakeFon()
	if p.CxParserTokenAheadReadFof(0).CxTokenText != "(" {
		p.VarSpecParse(kind, parent)
		return
	}
	p.CxParserTokenTakeFon()
	for p.CxParserTokenAheadReadFof(0).CxTokenTypeCode != CXTokenEnd && p.CxParserTokenAheadReadFof(0).CxTokenText != ")" {
		if p.CxParserTokenAheadReadFof(0).CxTokenTypeCode == CXTokenSemicolon {
			p.CxParserTokenTakeFon()
			continue
		}
		start := p.CxParserPosition
		p.VarSpecParse(kind, parent)
		if p.CxParserPosition == start {
			p.CxParserTokenTakeFon()
		}
	}
	p.CxParserTokenTakeFon()
	p.SkipStatement()
}

// VarSpecParse records the names of one var or const spec.
func (p *CXParser) VarSpecParse(kind NameDeclarationTypeName, parent NameParentText) {
	names := p.IdentListParse()
	if len(names) == 1 && (p.CxParserTokenAheadReadFof(0).CxTokenText == "func" || (p.CxParserTokenAheadReadFof(0).CxTokenText == "=" && p.CxParserTokenAheadReadFof(1).CxTokenText == "func")) {
		kind = "function_variable"
	}
	for _, identifierToken := range names {
		p.CxParserNameAddFon(identifierToken, kind, parent, parent == "")
	}
	p.SkipStatement()
}

// FuncParse records a package level function or method, its receiver,
// parameters, named results and body.
func (p *CXParser) FuncParse() {
	p.CxParserTokenTakeFon()
	var owner NameParentText
	var receiverType NameParentText
	var receiver []CXToken
	if p.CxParserTokenAheadReadFof(0).CxTokenText == "(" {
		receiver = p.ParenthesesParse()
		for i := len(receiver) - 1; i >= 0; i-- {
			if receiver[i].CxTokenTypeCode == CXTokenIdent {
				receiverType = NameParentText(receiver[i].CxTokenText)
				break
			}
		}
	}
	if p.CxParserTokenAheadReadFof(0).CxTokenTypeCode != CXTokenIdent {
		p.SkipStatement()
		return
	}
	identifierToken := p.CxParserTokenTakeFon()
	owner = NameParentText(identifierToken.CxTokenText)
	if receiverType != "" {
		p.CxParserNameAddFon(identifierToken, "method", receiverType, true)
		owner = receiverType + "." + NameParentText(identifierToken.CxTokenText)
		if len(receiver) >= 2 && receiver[0].CxTokenTypeCode == CXTokenIdent && receiver[1].CxTokenText != "." {
			p.CxParserNameAddFon(receiver[0], "receiver", owner, false)
		}
	} else {
		p.CxParserNameAddFon(identifierToken, "function", "", true)
	}
	if p.SignatureParse(owner) {
		p.BodyParse(owner)
	}
	p.SkipStatement()
}

// ParenthesesParse consumes a parenthesized list and returns its tokens
// without the outer parentheses.
func (p *CXParser) ParenthesesParse() []CXToken {
	var inner []CXToken
	p.CxParserTokenTakeFon()
	depth := 0
	for p.CxParserTokenAheadReadFof(0).CxTokenTypeCode != CXTokenEnd {
		token := p.CxParserTokenTakeFon()
		switch token.CxTokenText {
		case "(", "[", "{":
			depth++
		case ")", "]", "}":
			if depth == 0 {
				return inner
			}
			depth--
		}
		inner = append(inner, token)
	}
	return inner
}

// SignatureParse records parameters and named results, then consumes the
// result types. It reports whether a body brace follows.
func (p *CXParser) SignatureParse(owner NameParentText) bool {
	if p.CxParserTokenAheadReadFof(0).CxTokenText == "(" {
		p.ParameterListAdd(p.ParenthesesParse(), "parameter", owner)
	}
	if p.CxParserTokenAheadReadFof(0).CxTokenText == "(" {
		p.ParameterListAdd(p.ParenthesesParse(), "result", owner)
	}
	depth := 0
	for {
		token := p.CxParserTokenAheadReadFof(0)
		switch {
		case token.CxTokenTypeCode == CXTokenEnd:
			return false
		case token.CxTokenText == "{" && depth == 0:
			return true
		case token.CxTokenTypeCode == CXTokenSemicolon && depth == 0:
			return false
		case token.CxTokenText == "(" || token.CxTokenText == "[":
			depth++
		case token.CxTokenText == ")" || token.CxTokenText == "]" || token.CxTokenText == "," || token.CxTokenText == "}":
			if depth == 0 {
				return false
			}
			if token.CxTokenText != "," {
				depth--
			}
		}
		p.CxParserTokenTakeFon()
	}
}

// ParameterListAdd records the names of a parameter list. As in Go, the
// list is named when any comma separated group is a name and a type.
func (p *CXParser) ParameterListAdd(inner []CXToken, kind NameDeclarationTypeName, owner NameParentText) {
	var groups [][]CXToken
	var group []CXToken
	depth := 0
	for _, token := range inner {
		switch token.CxTokenText {
		case "(", "[", "{":
			depth++
		case ")", "]", "}":
			depth--
		}
		if token.CxTokenTypeCode == CXTokenSemicolon {
			continue
		}
		if token.CxTokenText == "," && depth == 0 {
			groups = append(groups, group)
			group = nil
			continue
		}
		group = append(group, token)
	}
	if len(group) > 0 {
		groups = append(groups, group)
	}
	named := false
	for _, group := range groups {
		if len(group) >= 2 && group[0].CxTokenTypeCode == CXTokenIdent && group[1].CxTokenText != "." {
			named = true
		}
	}
	if !named {
		return
	}
	for _, group := range groups {
		if len(group) > 0 && group[0].CxTokenTypeCode == CXTokenIdent {
			p.CxParserNameAddFon(group[0], kind, owner, false)
		}
	}
}

// BodyParse records the locals, labels, closures and local declarations of
// a function body, consuming it from its opening brace to its closing one.
func (p *CXParser) BodyParse(owner NameParentText) {
	p.CxParserTokenTakeFon()
	blocks := []bool{true}
	statementStart := true
	header := false
	loopHeader := false
	previous := CXToken{CxTokenTypeCode: CXTokenPunctuation, CxTokenText: "{"}
	for len(blocks) > 0 && p.CxParserTokenAheadReadFof(0).CxTokenTypeCode != CXTokenEnd {
		token := p.CxParserTokenAheadReadFof(0)
		if statementStart && blocks[len(blocks)-1] && token.CxTokenTypeCode == CXTokenIdent {
			statementStart = false
			if p.StatementParse(owner, loopHeader) {
				statementStart = true
				previous = CXToken{CxTokenTypeCode: CXTokenSemicolon}
				continue
			}
			token = p.CxParserTokenAheadReadFof(0)
			if CXControlKeywords[token.CxTokenText] {
				header = true
				loopHeader = loopHeader || token.CxTokenText == "for"
				p.CxParserTokenTakeFon()
				statementStart = true
				previous = token
				continue
			}
		}
		switch {
		case token.CxTokenText == "{":
			block := header || previous.CxTokenTypeCode == CXTokenSemicolon || previous.CxTokenText == ")" || previous.CxTokenText == "{" || previous.CxTokenText == "}" || previous.CxTokenText == ":"
			if previous.CxTokenTypeCode == CXTokenIdent && p.CxParserPosition >= 2 && p.CxParserTokens[p.CxParserPosition-2].CxTokenText == "]" {
				block = false
			}
			if previous.CxTokenTypeCode == CXTokenIdent && previous.CxTokenText == "else" {
				block = true
			}
			blocks = append(blocks, block)
			if block {
				header = false
				loopHeader = false
				statementStart = true
			}
		case token.CxTokenText == "}":
			blocks = blocks[:len(blocks)-1]
			statementStart = len(blocks) > 0 && blocks[len(blocks)-1]
		case token.CxTokenTypeCode == CXTokenSemicolon:
			statementStart = blocks[len(blocks)-1]
		case token.CxTokenTypeCode == CXTokenIdent && token.CxTokenText == "func":
			p.CxParserTokenTakeFon()
			if p.SignatureParse(owner) {
				previous = CXToken{CxTokenTypeCode: CXTokenPunctuation, CxTokenText: ")"}
				continue
			}
			previous = token
			continue
		}
		previous = p.CxParserTokenTakeFon()
	}
}

// StatementParse records the names a statement declares at its start and
// reports whether it consumed the statement. In a for header a short
// variable declaration declares loop variables.
func (p *CXParser) StatementParse(owner NameParentText, loopHeader bool) bool {
	token := p.CxParserTokenAheadReadFof(0)
	switch token.CxTokenText {
	case "var":
		p.VarParse("local_variable", owner)
		return true
	case "const":
		p.VarParse("local_constant", owner)
		return true
	case "type":
		p.TypeParse(owner)
		return true
	case "case", "default":
		depth := 0
		for done := false; !done && p.CxParserTokenAheadReadFof(0).CxTokenTypeCode != CXTokenEnd; {
			current := p.CxParserTokenTakeFon()
			switch current.CxTokenText {
			case "(", "[", "{":
				depth++
			case ")", "]", "}":
				depth--
			}
			done = current.CxTokenText == ":" && depth == 0
		}
		return true
	}
	if p.CxParserTokenAheadReadFof(1).CxTokenText == ":" {
		p.CxParserNameAddFon(p.CxParserTokenTakeFon(), "label", owner, false)
		p.CxParserTokenTakeFon()
		return true
	}
	start := p.CxParserPosition
	names := p.IdentListParse()
	if p.CxParserTokenAheadReadFof(0).CxTokenText != ":=" {
		p.CxParserPosition = start
		return false
	}
	p.CxParserTokenTakeFon()
	kind := NameDeclarationTypeName("local_variable")
	if len(names) == 1 && p.CxParserTokenAheadReadFof(0).CxTokenText == "func" {
		kind = "function_variable"
	} else if loopHeader {
		kind = "loop_variable"
	}
	for _, identifierToken := range names {
		p.CxParserNameAddFon(identifierToken, kind, owner, false)
	}
	return false
}
