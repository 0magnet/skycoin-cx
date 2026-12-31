package reflecttable

// ReflectTypeNameGid names one ReflectTypeName.
type ReflectTypeNameGid int64

const (
	ReflectTypeNameGidTypeNumber      uint8              = 0x11
	ReflectTypeNameGidGenerationFirst uint32             = 1
	ReflectTypeNameGidGenerationLast  uint32             = 0x00FFFFFF
	ReflectTypeNameGidNil             ReflectTypeNameGid = 0
)

func ReflectTypeNameGidMake(generation uint32, index uint32) ReflectTypeNameGid {
	return ReflectTypeNameGid(uint64(ReflectTypeNameGidTypeNumber)<<56 | uint64(generation&ReflectTypeNameGidGenerationLast)<<32 | uint64(index))
}

func ReflectTypeNameGidReadTypeNumber(gid ReflectTypeNameGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func ReflectTypeNameGidReadGeneration(gid ReflectTypeNameGid) uint32 {
	return uint32(uint64(gid)>>32) & ReflectTypeNameGidGenerationLast
}

func ReflectTypeNameGidReadIndex(gid ReflectTypeNameGid) uint32 {
	return uint32(uint64(gid))
}
