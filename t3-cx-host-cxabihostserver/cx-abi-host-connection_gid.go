package cxabihostserver

// CxAbiHostConnectionGid names one CxAbiHostConnection.
type CxAbiHostConnectionGid int64

const (
	CxAbiHostConnectionGidTypeNumber      uint8                  = 0x28
	CxAbiHostConnectionGidGenerationFirst uint32                 = 1
	CxAbiHostConnectionGidGenerationLast  uint32                 = 0x00FFFFFF
	CxAbiHostConnectionGidNil             CxAbiHostConnectionGid = 0
)

func CxAbiHostConnectionGidMake(generation uint32, index uint32) CxAbiHostConnectionGid {
	return CxAbiHostConnectionGid(uint64(CxAbiHostConnectionGidTypeNumber)<<56 | uint64(generation&CxAbiHostConnectionGidGenerationLast)<<32 | uint64(index))
}

func CxAbiHostConnectionGidReadTypeNumber(gid CxAbiHostConnectionGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CxAbiHostConnectionGidReadGeneration(gid CxAbiHostConnectionGid) uint32 {
	return uint32(uint64(gid)>>32) & CxAbiHostConnectionGidGenerationLast
}

func CxAbiHostConnectionGidReadIndex(gid CxAbiHostConnectionGid) uint32 {
	return uint32(uint64(gid))
}
