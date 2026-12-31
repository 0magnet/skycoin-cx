package ast

import (
	stringpool "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-names-stored-once"
)

// GlobalConstantKey names a global that a const declares, by its package and
// name.
type GlobalConstantKey struct {
	GlobalConstantKeyPackage CXPackageIndex
	GlobalConstantKeyName    stringpool.StringGid
}
