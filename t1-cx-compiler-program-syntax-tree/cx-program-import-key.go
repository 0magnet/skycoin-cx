package ast

import stringpool "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-names-stored-once"

// CXProgramImportKey names the import of package ImportName by package
// ImportPackage.
type CXProgramImportKey struct {
	ImportPackage stringpool.StringGid
	ImportName    stringpool.StringGid
}
