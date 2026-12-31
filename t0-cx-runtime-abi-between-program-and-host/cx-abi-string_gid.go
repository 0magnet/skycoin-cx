package cxabi

// CxAbiStringGid names one CxAbiString.
type CxAbiStringGid int64

const (
	CxAbiStringGidTypeNumber      uint8          = 0x21
	CxAbiStringGidGenerationFirst uint32         = 1
	CxAbiStringGidGenerationLast  uint32         = 0x00FFFFFF
	CxAbiStringGidNil             CxAbiStringGid = 0
)

func CxAbiStringGidMake(generation uint32, index uint32) CxAbiStringGid {
	return CxAbiStringGid(uint64(CxAbiStringGidTypeNumber)<<56 | uint64(generation&CxAbiStringGidGenerationLast)<<32 | uint64(index))
}

func CxAbiStringGidReadTypeNumber(gid CxAbiStringGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CxAbiStringGidReadGeneration(gid CxAbiStringGid) uint32 {
	return uint32(uint64(gid)>>32) & CxAbiStringGidGenerationLast
}

func CxAbiStringGidReadIndex(gid CxAbiStringGid) uint32 {
	return uint32(uint64(gid))
}
