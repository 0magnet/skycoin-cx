package stringpool

// StringGid names one String.
type StringGid int64

const (
	StringGidTypeNumber      uint8     = 0x0F
	StringGidGenerationFirst uint32    = 1
	StringGidGenerationLast  uint32    = 0x00FFFFFF
	StringGidNil             StringGid = 0
)

func StringGidMake(generation uint32, index uint32) StringGid {
	return StringGid(uint64(StringGidTypeNumber)<<56 | uint64(generation&StringGidGenerationLast)<<32 | uint64(index))
}

func StringGidReadTypeNumber(gid StringGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func StringGidReadGeneration(gid StringGid) uint32 {
	return uint32(uint64(gid)>>32) & StringGidGenerationLast
}

func StringGidReadIndex(gid StringGid) uint32 {
	return uint32(uint64(gid))
}
