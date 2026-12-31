package ast

// CXTypeSignatureArrayGid names one CXTypeSignatureArray.
type CXTypeSignatureArrayGid int64

const (
	CXTypeSignatureArrayGidTypeNumber      uint8                   = 0x0C
	CXTypeSignatureArrayGidGenerationFirst uint32                  = 1
	CXTypeSignatureArrayGidGenerationLast  uint32                  = 0x00FFFFFF
	CXTypeSignatureArrayGidNil             CXTypeSignatureArrayGid = 0
)

func CXTypeSignatureArrayGidMake(generation uint32, index uint32) CXTypeSignatureArrayGid {
	return CXTypeSignatureArrayGid(uint64(CXTypeSignatureArrayGidTypeNumber)<<56 | uint64(generation&CXTypeSignatureArrayGidGenerationLast)<<32 | uint64(index))
}

func CXTypeSignatureArrayGidReadTypeNumber(gid CXTypeSignatureArrayGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CXTypeSignatureArrayGidReadGeneration(gid CXTypeSignatureArrayGid) uint32 {
	return uint32(uint64(gid)>>32) & CXTypeSignatureArrayGidGenerationLast
}

func CXTypeSignatureArrayGidReadIndex(gid CXTypeSignatureArrayGid) uint32 {
	return uint32(uint64(gid))
}
