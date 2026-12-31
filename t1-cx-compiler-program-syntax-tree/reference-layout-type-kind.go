package ast

// ReferenceLayoutTypeKind is what a ReferenceLayout value is.
type ReferenceLayoutTypeKind uint8

const (
	// ReferenceLayoutTypeKindPointer is a pointer, followed to the value it points to.
	ReferenceLayoutTypeKindPointer ReferenceLayoutTypeKind = iota + 1
	// ReferenceLayoutTypeKindSlice is a slice, followed to each element.
	ReferenceLayoutTypeKindSlice
	// ReferenceLayoutTypeKindText is a str, whose object holds no references.
	ReferenceLayoutTypeKindText
	// ReferenceLayoutTypeKindArray is an array, walked element by element in place.
	ReferenceLayoutTypeKindArray
	// ReferenceLayoutTypeKindStruct is a struct, walked field by field in place.
	ReferenceLayoutTypeKindStruct
)
