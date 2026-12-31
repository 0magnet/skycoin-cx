package cx

// cxAbiLlmContextGid names one CxAbiLlmContext.
type cxAbiLlmContextGid int64

const (
	cxAbiLlmContextGidTypeNumber      uint8              = 0x25
	cxAbiLlmContextGidGenerationFirst uint32             = 1
	cxAbiLlmContextGidGenerationLast  uint32             = 0x00FFFFFF
	cxAbiLlmContextGidNil             cxAbiLlmContextGid = 0
)

func cxAbiLlmContextGidMake(generation uint32, index uint32) cxAbiLlmContextGid {
	return cxAbiLlmContextGid(uint64(cxAbiLlmContextGidTypeNumber)<<56 | uint64(generation&cxAbiLlmContextGidGenerationLast)<<32 | uint64(index))
}

func cxAbiLlmContextGidReadTypeNumber(gid cxAbiLlmContextGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func cxAbiLlmContextGidReadGeneration(gid cxAbiLlmContextGid) uint32 {
	return uint32(uint64(gid)>>32) & cxAbiLlmContextGidGenerationLast
}

func cxAbiLlmContextGidReadIndex(gid cxAbiLlmContextGid) uint32 {
	return uint32(uint64(gid))
}
