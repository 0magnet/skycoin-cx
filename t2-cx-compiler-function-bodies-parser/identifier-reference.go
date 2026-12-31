package fullparsing

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// IdentifierReference is a name an expression uses, as the member Name of
// the name IdentifierReferenceQualifier before a period, which is "" for a
// name that stands alone.
type IdentifierReference struct {
	IdentifierReferenceQualifier ast.CXNameText
	IdentifierReferenceName      ast.CXNameText
}
