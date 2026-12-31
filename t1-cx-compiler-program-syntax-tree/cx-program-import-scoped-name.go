package ast

import stringpool "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-names-stored-once"

// CXProgramImportScopedName is one name an import into scope lists, at its
// position.
type CXProgramImportScopedName struct {
	ImportScopedNameText     stringpool.StringGid
	ImportScopedNamePosition CXProgramImportPosition
}
