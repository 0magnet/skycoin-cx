package cxabihostllmserver

// CxAbiLlmContextGid names one CxAbiLlmContext.
type CxAbiLlmContextGid int64

const (
	CxAbiLlmContextGidTypeNumber      uint8              = 0x25
	CxAbiLlmContextGidGenerationFirst uint32             = 1
	CxAbiLlmContextGidGenerationLast  uint32             = 0x00FFFFFF
	CxAbiLlmContextGidNil             CxAbiLlmContextGid = 0
)

func CxAbiLlmContextGidMake(generation uint32, index uint32) CxAbiLlmContextGid {
	return CxAbiLlmContextGid(uint64(CxAbiLlmContextGidTypeNumber)<<56 | uint64(generation&CxAbiLlmContextGidGenerationLast)<<32 | uint64(index))
}

func CxAbiLlmContextGidReadTypeNumber(gid CxAbiLlmContextGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CxAbiLlmContextGidReadGeneration(gid CxAbiLlmContextGid) uint32 {
	return uint32(uint64(gid)>>32) & CxAbiLlmContextGidGenerationLast
}

func CxAbiLlmContextGidReadIndex(gid CxAbiLlmContextGid) uint32 {
	return uint32(uint64(gid))
}
