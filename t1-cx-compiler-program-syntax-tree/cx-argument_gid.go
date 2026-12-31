package ast

// CXArgumentGid names one CXArgument.
type CXArgumentGid int64

const (
	CXArgumentGidTypeNumber      uint8         = 0x09
	CXArgumentGidGenerationFirst uint32        = 1
	CXArgumentGidGenerationLast  uint32        = 0x00FFFFFF
	CXArgumentGidNil             CXArgumentGid = 0
)

func CXArgumentGidMake(generation uint32, index uint32) CXArgumentGid {
	return CXArgumentGid(uint64(CXArgumentGidTypeNumber)<<56 | uint64(generation&CXArgumentGidGenerationLast)<<32 | uint64(index))
}

func CXArgumentGidReadTypeNumber(gid CXArgumentGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CXArgumentGidReadGeneration(gid CXArgumentGid) uint32 {
	return uint32(uint64(gid)>>32) & CXArgumentGidGenerationLast
}

func CXArgumentGidReadIndex(gid CXArgumentGid) uint32 {
	return uint32(uint64(gid))
}
