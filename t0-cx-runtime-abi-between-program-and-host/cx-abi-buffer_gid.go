package cxabi

// CxAbiBufferGid names one CxAbiBuffer.
type CxAbiBufferGid int64

const (
	CxAbiBufferGidTypeNumber      uint8          = 0x22
	CxAbiBufferGidGenerationFirst uint32         = 1
	CxAbiBufferGidGenerationLast  uint32         = 0x00FFFFFF
	CxAbiBufferGidNil             CxAbiBufferGid = 0
)

func CxAbiBufferGidMake(generation uint32, index uint32) CxAbiBufferGid {
	return CxAbiBufferGid(uint64(CxAbiBufferGidTypeNumber)<<56 | uint64(generation&CxAbiBufferGidGenerationLast)<<32 | uint64(index))
}

func CxAbiBufferGidReadTypeNumber(gid CxAbiBufferGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CxAbiBufferGidReadGeneration(gid CxAbiBufferGid) uint32 {
	return uint32(uint64(gid)>>32) & CxAbiBufferGidGenerationLast
}

func CxAbiBufferGidReadIndex(gid CxAbiBufferGid) uint32 {
	return uint32(uint64(gid))
}
