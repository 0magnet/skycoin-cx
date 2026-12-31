package reflecttable

// ReflectFunctionGid names one ReflectFunction.
type ReflectFunctionGid int64

const (
	ReflectFunctionGidTypeNumber      uint8              = 0x41
	ReflectFunctionGidGenerationFirst uint32             = 1
	ReflectFunctionGidGenerationLast  uint32             = 0x00FFFFFF
	ReflectFunctionGidNil             ReflectFunctionGid = 0
)

func ReflectFunctionGidMake(generation uint32, index uint32) ReflectFunctionGid {
	return ReflectFunctionGid(uint64(ReflectFunctionGidTypeNumber)<<56 | uint64(generation&ReflectFunctionGidGenerationLast)<<32 | uint64(index))
}

func ReflectFunctionGidReadTypeNumber(gid ReflectFunctionGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func ReflectFunctionGidReadGeneration(gid ReflectFunctionGid) uint32 {
	return uint32(uint64(gid)>>32) & ReflectFunctionGidGenerationLast
}

func ReflectFunctionGidReadIndex(gid ReflectFunctionGid) uint32 {
	return uint32(uint64(gid))
}
