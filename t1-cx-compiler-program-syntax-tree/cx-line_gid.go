package ast

// CXLineGid names one CXLine.
type CXLineGid int64

const (
	CXLineGidTypeNumber      uint8     = 0x08
	CXLineGidGenerationFirst uint32    = 1
	CXLineGidGenerationLast  uint32    = 0x00FFFFFF
	CXLineGidNil             CXLineGid = 0
)

func CXLineGidMake(generation uint32, index uint32) CXLineGid {
	return CXLineGid(uint64(CXLineGidTypeNumber)<<56 | uint64(generation&CXLineGidGenerationLast)<<32 | uint64(index))
}

func CXLineGidReadTypeNumber(gid CXLineGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CXLineGidReadGeneration(gid CXLineGid) uint32 {
	return uint32(uint64(gid)>>32) & CXLineGidGenerationLast
}

func CXLineGidReadIndex(gid CXLineGid) uint32 {
	return uint32(uint64(gid))
}
