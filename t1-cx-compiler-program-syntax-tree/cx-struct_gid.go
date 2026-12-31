package ast

// CXStructGid names one CXStruct.
type CXStructGid int64

const (
	CXStructGidTypeNumber      uint8       = 0x05
	CXStructGidGenerationFirst uint32      = 1
	CXStructGidGenerationLast  uint32      = 0x00FFFFFF
	CXStructGidNil             CXStructGid = 0
)

func CXStructGidMake(generation uint32, index uint32) CXStructGid {
	return CXStructGid(uint64(CXStructGidTypeNumber)<<56 | uint64(generation&CXStructGidGenerationLast)<<32 | uint64(index))
}

func CXStructGidReadTypeNumber(gid CXStructGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CXStructGidReadGeneration(gid CXStructGid) uint32 {
	return uint32(uint64(gid)>>32) & CXStructGidGenerationLast
}

func CXStructGidReadIndex(gid CXStructGid) uint32 {
	return uint32(uint64(gid))
}
