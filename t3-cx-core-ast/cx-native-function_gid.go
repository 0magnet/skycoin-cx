package ast

// CXNativeFunctionGid names one CXNativeFunction.
type CXNativeFunctionGid int64

const (
	CXNativeFunctionGidTypeNumber      uint8               = 0x04
	CXNativeFunctionGidGenerationFirst uint32              = 1
	CXNativeFunctionGidGenerationLast  uint32              = 0x00FFFFFF
	CXNativeFunctionGidNil             CXNativeFunctionGid = 0
)

func CXNativeFunctionGidMake(generation uint32, index uint32) CXNativeFunctionGid {
	return CXNativeFunctionGid(uint64(CXNativeFunctionGidTypeNumber)<<56 | uint64(generation&CXNativeFunctionGidGenerationLast)<<32 | uint64(index))
}

func CXNativeFunctionGidReadTypeNumber(gid CXNativeFunctionGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CXNativeFunctionGidReadGeneration(gid CXNativeFunctionGid) uint32 {
	return uint32(uint64(gid)>>32) & CXNativeFunctionGidGenerationLast
}

func CXNativeFunctionGidReadIndex(gid CXNativeFunctionGid) uint32 {
	return uint32(uint64(gid))
}
