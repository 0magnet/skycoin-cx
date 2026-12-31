package ast

import (
	stringpool "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-names-stored-once"
)

// OsProfile is one running CPU profile, the Gid of its path in
// OsLibraryPool and the function that stops it.
type OsProfile struct {
	OsProfilePath stringpool.StringGid
	OsProfileStop func() error
}
