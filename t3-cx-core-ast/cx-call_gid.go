package ast

// CXCallGid names one CXCall.
type CXCallGid int64

const (
	CXCallGidTypeNumber      uint8     = 0x0E
	CXCallGidGenerationFirst uint32    = 1
	CXCallGidGenerationLast  uint32    = 0x00FFFFFF
	CXCallGidNil             CXCallGid = 0
)

func CXCallGidMake(generation uint32, index uint32) CXCallGid {
	return CXCallGid(uint64(CXCallGidTypeNumber)<<56 | uint64(generation&CXCallGidGenerationLast)<<32 | uint64(index))
}

func CXCallGidReadTypeNumber(gid CXCallGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CXCallGidReadGeneration(gid CXCallGid) uint32 {
	return uint32(uint64(gid)>>32) & CXCallGidGenerationLast
}

func CXCallGidReadIndex(gid CXCallGid) uint32 {
	return uint32(uint64(gid))
}
