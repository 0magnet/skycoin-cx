package llvm

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
)

// debugTypeKey is a variable type of the metadata, its type code, the type
// name of a type that is not scalar and its size.
type debugTypeKey struct {
	debugTypeKeyCode      valuetypes.CxTypeCode
	debugTypeKeyName      ir.CxIrImageNameText
	debugTypeKeySizeBytes uint32
}
