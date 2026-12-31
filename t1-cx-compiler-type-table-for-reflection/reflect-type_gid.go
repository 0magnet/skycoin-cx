package reflecttable

// ReflectTypeGid names one ReflectType.
type ReflectTypeGid int64

const (
	ReflectTypeGidTypeNumber      uint8          = 0x40
	ReflectTypeGidGenerationFirst uint32         = 1
	ReflectTypeGidGenerationLast  uint32         = 0x00FFFFFF
	ReflectTypeGidNil             ReflectTypeGid = 0
)

func ReflectTypeGidMake(generation uint32, index uint32) ReflectTypeGid {
	return ReflectTypeGid(uint64(ReflectTypeGidTypeNumber)<<56 | uint64(generation&ReflectTypeGidGenerationLast)<<32 | uint64(index))
}

func ReflectTypeGidReadTypeNumber(gid ReflectTypeGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func ReflectTypeGidReadGeneration(gid ReflectTypeGid) uint32 {
	return uint32(uint64(gid)>>32) & ReflectTypeGidGenerationLast
}

func ReflectTypeGidReadIndex(gid ReflectTypeGid) uint32 {
	return uint32(uint64(gid))
}
