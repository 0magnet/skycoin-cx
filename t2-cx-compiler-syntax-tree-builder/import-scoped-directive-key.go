package astbuild

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// importScopedDirectiveKey is a line of a file.
type importScopedDirectiveKey struct {
	file ast.SourceFileGid
	line int
}
