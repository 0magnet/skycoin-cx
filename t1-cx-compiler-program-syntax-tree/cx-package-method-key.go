package ast

import (
	stringpool "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-names-stored-once"
)

// CXPackageMethodKey names a method by the name of its receiver struct and
// its own name.
type CXPackageMethodKey struct {
	CXPackageMethodKeyStruct stringpool.StringGid
	CXPackageMethodKeyMethod stringpool.StringGid
}
