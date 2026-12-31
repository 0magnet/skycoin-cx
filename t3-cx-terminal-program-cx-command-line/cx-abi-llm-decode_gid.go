package cx

// cxAbiLlmDecodeGid names one CxAbiLlmDecode.
type cxAbiLlmDecodeGid int64

const (
	cxAbiLlmDecodeGidTypeNumber      uint8             = 0x26
	cxAbiLlmDecodeGidGenerationFirst uint32            = 1
	cxAbiLlmDecodeGidGenerationLast  uint32            = 0x00FFFFFF
	cxAbiLlmDecodeGidNil             cxAbiLlmDecodeGid = 0
)

func cxAbiLlmDecodeGidMake(generation uint32, index uint32) cxAbiLlmDecodeGid {
	return cxAbiLlmDecodeGid(uint64(cxAbiLlmDecodeGidTypeNumber)<<56 | uint64(generation&cxAbiLlmDecodeGidGenerationLast)<<32 | uint64(index))
}

func cxAbiLlmDecodeGidReadTypeNumber(gid cxAbiLlmDecodeGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func cxAbiLlmDecodeGidReadGeneration(gid cxAbiLlmDecodeGid) uint32 {
	return uint32(uint64(gid)>>32) & cxAbiLlmDecodeGidGenerationLast
}

func cxAbiLlmDecodeGidReadIndex(gid cxAbiLlmDecodeGid) uint32 {
	return uint32(uint64(gid))
}
