package cxabi

// A gid has the library resource form, docs/GidVariants.md: the index
// in bits 0 to 31, the generation in bits 32 to 55 and the tag above them.
const (
	cxAbiGidGenerationShift   = 32
	cxAbiGidTagShift          = 56
	cxAbiGidGenerationMaximum = 1<<24 - 1
)

// CxAbiGidMakeFof returns the gid of a table row in its generation.
func CxAbiGidMakeFof(tag uint8, index int, generation uint32) int64 {
	return int64(tag)<<cxAbiGidTagShift | int64(generation)<<cxAbiGidGenerationShift | int64(index)
}

// CxAbiGidIndexReadFof returns the row of gid, false for a gid of another tag or
// outside a table of count rows. The caller compares the generation.
func CxAbiGidIndexReadFof(gid int64, tag uint8, count int) (index int, generation uint32, valid bool) {
	row := uint32(gid)
	generation = uint32(gid>>cxAbiGidGenerationShift) & cxAbiGidGenerationMaximum
	return int(row), generation, uint8(gid>>cxAbiGidTagShift) == tag && uint64(row) < uint64(count) && generation != 0
}

// CxAbiGidGenerationIncrementFof returns the generation after generation, never 0.
func CxAbiGidGenerationIncrementFof(generation uint32) uint32 {
	if generation >= cxAbiGidGenerationMaximum {
		return 1
	}
	return generation + 1
}
