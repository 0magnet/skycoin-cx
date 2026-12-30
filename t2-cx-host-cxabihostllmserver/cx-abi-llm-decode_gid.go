package cxabihostllmserver

// CxAbiLlmDecodeGid names one CxAbiLlmDecode.
type CxAbiLlmDecodeGid int64

const (
	CxAbiLlmDecodeGidTypeNumber      uint8             = 0x26
	CxAbiLlmDecodeGidGenerationFirst uint32            = 1
	CxAbiLlmDecodeGidGenerationLast  uint32            = 0x00FFFFFF
	CxAbiLlmDecodeGidNil             CxAbiLlmDecodeGid = 0
)

func CxAbiLlmDecodeGidMake(generation uint32, index uint32) CxAbiLlmDecodeGid {
	return CxAbiLlmDecodeGid(uint64(CxAbiLlmDecodeGidTypeNumber)<<56 | uint64(generation&CxAbiLlmDecodeGidGenerationLast)<<32 | uint64(index))
}

func CxAbiLlmDecodeGidReadTypeNumber(gid CxAbiLlmDecodeGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CxAbiLlmDecodeGidReadGeneration(gid CxAbiLlmDecodeGid) uint32 {
	return uint32(uint64(gid)>>32) & CxAbiLlmDecodeGidGenerationLast
}

func CxAbiLlmDecodeGidReadIndex(gid CxAbiLlmDecodeGid) uint32 {
	return uint32(uint64(gid))
}
