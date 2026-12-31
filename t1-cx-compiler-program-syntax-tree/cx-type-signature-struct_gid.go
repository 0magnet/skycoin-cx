package ast

// CXTypeSignatureStructGid names one CXTypeSignatureStruct.
type CXTypeSignatureStructGid int64

const (
	CXTypeSignatureStructGidTypeNumber      uint8                    = 0x0D
	CXTypeSignatureStructGidGenerationFirst uint32                   = 1
	CXTypeSignatureStructGidGenerationLast  uint32                   = 0x00FFFFFF
	CXTypeSignatureStructGidNil             CXTypeSignatureStructGid = 0
)

func CXTypeSignatureStructGidMake(generation uint32, index uint32) CXTypeSignatureStructGid {
	return CXTypeSignatureStructGid(uint64(CXTypeSignatureStructGidTypeNumber)<<56 | uint64(generation&CXTypeSignatureStructGidGenerationLast)<<32 | uint64(index))
}

func CXTypeSignatureStructGidReadTypeNumber(gid CXTypeSignatureStructGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CXTypeSignatureStructGidReadGeneration(gid CXTypeSignatureStructGid) uint32 {
	return uint32(uint64(gid)>>32) & CXTypeSignatureStructGidGenerationLast
}

func CXTypeSignatureStructGidReadIndex(gid CXTypeSignatureStructGid) uint32 {
	return uint32(uint64(gid))
}
