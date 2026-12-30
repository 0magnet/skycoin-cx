package ast

// CXTypeSignatureGid names one CXTypeSignature.
type CXTypeSignatureGid int64

const (
	CXTypeSignatureGidTypeNumber      uint8              = 0x0B
	CXTypeSignatureGidGenerationFirst uint32             = 1
	CXTypeSignatureGidGenerationLast  uint32             = 0x00FFFFFF
	CXTypeSignatureGidNil             CXTypeSignatureGid = 0
)

func CXTypeSignatureGidMake(generation uint32, index uint32) CXTypeSignatureGid {
	return CXTypeSignatureGid(uint64(CXTypeSignatureGidTypeNumber)<<56 | uint64(generation&CXTypeSignatureGidGenerationLast)<<32 | uint64(index))
}

func CXTypeSignatureGidReadTypeNumber(gid CXTypeSignatureGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CXTypeSignatureGidReadGeneration(gid CXTypeSignatureGid) uint32 {
	return uint32(uint64(gid)>>32) & CXTypeSignatureGidGenerationLast
}

func CXTypeSignatureGidReadIndex(gid CXTypeSignatureGid) uint32 {
	return uint32(uint64(gid))
}
