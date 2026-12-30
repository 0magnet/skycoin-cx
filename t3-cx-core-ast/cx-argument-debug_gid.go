package ast

// CXArgumentDebugGid names one CXArgumentDebug.
type CXArgumentDebugGid int64

const (
	CXArgumentDebugGidTypeNumber      uint8              = 0x0A
	CXArgumentDebugGidGenerationFirst uint32             = 1
	CXArgumentDebugGidGenerationLast  uint32             = 0x00FFFFFF
	CXArgumentDebugGidNil             CXArgumentDebugGid = 0
)

func CXArgumentDebugGidMake(generation uint32, index uint32) CXArgumentDebugGid {
	return CXArgumentDebugGid(uint64(CXArgumentDebugGidTypeNumber)<<56 | uint64(generation&CXArgumentDebugGidGenerationLast)<<32 | uint64(index))
}

func CXArgumentDebugGidReadTypeNumber(gid CXArgumentDebugGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CXArgumentDebugGidReadGeneration(gid CXArgumentDebugGid) uint32 {
	return uint32(uint64(gid)>>32) & CXArgumentDebugGidGenerationLast
}

func CXArgumentDebugGidReadIndex(gid CXArgumentDebugGid) uint32 {
	return uint32(uint64(gid))
}
