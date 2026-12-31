package ast

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	stringpool "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-names-stored-once"
)

type CXTypeSignature struct {
	Index   CXTypeSignatureIndex
	NameGid stringpool.StringGid
	Offset  valuetypes.CxMemoryAddress
	Type    CXTypeSignatureType
	Package CXPackageIndex

	PassBy int  // pass by value or reference
	Deref  bool // true if it is dereferencing a pointer, array or slice

	// if type is complex, meta is complex id
	// if type is struct, meta is CXTypeSignatureStruct id
	// if type is array, meta is CXTypeSignatureArray id
	// if type is atomic, meta is the atomic type
	Meta int

	ArgDetails CXArgumentDebugGid // file name and line, shared with the CXArgument it was made from
}
