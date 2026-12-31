package ast

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// ReferenceLayout describes where a value holds pointers, slices and strs. A nil
// *ReferenceLayout holds none.
type ReferenceLayout struct {
	ReferenceLayoutTypeKind ReferenceLayoutTypeKind
	// ReferenceLayoutElement is the pointee, slice element or array element, nil when
	// it holds no references.
	ReferenceLayoutElement *ReferenceLayout
	// ReferenceLayoutElementSizeBytes is the size of a slice or array element.
	ReferenceLayoutElementSizeBytes valuetypes.CxMemoryAddress
	// ReferenceLayoutElementCount is the length of an array.
	ReferenceLayoutElementCount valuetypes.CxMemoryAddress
	// ReferenceLayoutFields are the fields of a struct that hold references.
	ReferenceLayoutFields []ReferenceLayoutField
	// ReferenceLayoutIndex is the position of a pointer or slice type in
	// CollectionScratchMemoryTypes plus one, set by CollectionScratchMemoryTypeAddFon. 0 is not added.
	ReferenceLayoutIndex valuetypes.CxMemoryAddress
}
