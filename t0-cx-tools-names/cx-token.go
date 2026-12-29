package main

// CXToken is one token with its 1-based line and byte column.
type CXToken struct {
	CxTokenTypeCode CxTokenTypeCode
	CxTokenText     CXTokenText
	CxTokenLine     int
	CxTokenColumn   int
}
