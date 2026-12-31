package astbuild

import (
	stringpool "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-names-stored-once"
)

// importScopedState holds the names of the function being parsed that hide
// the imports into scope, and the shorthands it read, see #487.
type importScopedState struct {
	locals     map[stringpool.StringGid]bool
	shorthands map[importScopedShorthandKey]importScopedShorthand
}
