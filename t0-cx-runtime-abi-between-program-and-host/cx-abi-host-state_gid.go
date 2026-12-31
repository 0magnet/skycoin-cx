package cxabi

// CxAbiHostStateGid names one CxAbiHostState.
type CxAbiHostStateGid int64

const (
	CxAbiHostStateGidTypeNumber      uint8             = 0x27
	CxAbiHostStateGidGenerationFirst uint32            = 1
	CxAbiHostStateGidGenerationLast  uint32            = 0x00FFFFFF
	CxAbiHostStateGidNil             CxAbiHostStateGid = 0
)

func CxAbiHostStateGidMake(generation uint32, index uint32) CxAbiHostStateGid {
	return CxAbiHostStateGid(uint64(CxAbiHostStateGidTypeNumber)<<56 | uint64(generation&CxAbiHostStateGidGenerationLast)<<32 | uint64(index))
}

func CxAbiHostStateGidReadTypeNumber(gid CxAbiHostStateGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CxAbiHostStateGidReadGeneration(gid CxAbiHostStateGid) uint32 {
	return uint32(uint64(gid)>>32) & CxAbiHostStateGidGenerationLast
}

func CxAbiHostStateGidReadIndex(gid CxAbiHostStateGid) uint32 {
	return uint32(uint64(gid))
}
