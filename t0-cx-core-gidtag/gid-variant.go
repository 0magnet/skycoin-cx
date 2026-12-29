package gidtag

// GidVariant is the bit layout of a Gid. Bits 0 to 31 are the index and 56 to
// 63 the tag in every variant, the variants differ in bits 32 to 55.
type GidVariant uint8

const (
	// GidVariantObject has a 24 bit generation that changes on each release.
	GidVariantObject GidVariant = 1
	// GidVariantInterned is never released, its generation stays 1.
	GidVariantInterned GidVariant = 2
	// GidVariantType has the kind in bits 32 to 39 and a 16 bit generation in
	// 40 to 55, see decision D153.
	GidVariantType GidVariant = 3
	// GidVariantLibraryResource has the object layout. A system library
	// releases its slot when the resource is closed.
	GidVariantLibraryResource GidVariant = 4
)
