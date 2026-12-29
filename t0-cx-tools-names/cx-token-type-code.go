package main

// CxTokenTypeCode is the lexical class of a CX token.
type CxTokenTypeCode int

// The CX token kinds. CXTokenSemicolon covers both written and newline
// inserted semicolons, as in Go.
const (
	CXTokenEnd CxTokenTypeCode = iota
	CXTokenIdent
	CXTokenNumber
	CXTokenString
	CXTokenPunctuation
	CXTokenSemicolon
)
