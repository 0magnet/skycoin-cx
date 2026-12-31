package ast

import (
	"fmt"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// serializeUnusedMngError is a manager with objects that the serialized form
// does not carry, one no compile stage fills yet.
type serializeUnusedMngError struct {
	serializeUnusedMngErrorObjectTypeName valuetypes.CXTypeName
}

func (unused serializeUnusedMngError) Error() string {
	return fmt.Sprintf("cannot serialize the program: %sMng holds objects and the serialized form does not carry them yet", unused.serializeUnusedMngErrorObjectTypeName)
}
