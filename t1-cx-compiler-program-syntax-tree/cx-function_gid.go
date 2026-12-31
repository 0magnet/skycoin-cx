package ast

// CXFunctionGid names one CXFunction.
type CXFunctionGid int64

const (
	CXFunctionGidTypeNumber      uint8         = 0x03
	CXFunctionGidGenerationFirst uint32        = 1
	CXFunctionGidGenerationLast  uint32        = 0x00FFFFFF
	CXFunctionGidNil             CXFunctionGid = 0
)

func CXFunctionGidMake(generation uint32, index uint32) CXFunctionGid {
	return CXFunctionGid(uint64(CXFunctionGidTypeNumber)<<56 | uint64(generation&CXFunctionGidGenerationLast)<<32 | uint64(index))
}

func CXFunctionGidReadTypeNumber(gid CXFunctionGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CXFunctionGidReadGeneration(gid CXFunctionGid) uint32 {
	return uint32(uint64(gid)>>32) & CXFunctionGidGenerationLast
}

func CXFunctionGidReadIndex(gid CXFunctionGid) uint32 {
	return uint32(uint64(gid))
}
