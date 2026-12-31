package ast

// CXAtomicOperatorGid names one CXAtomicOperator.
type CXAtomicOperatorGid int64

const (
	CXAtomicOperatorGidTypeNumber      uint8               = 0x07
	CXAtomicOperatorGidGenerationFirst uint32              = 1
	CXAtomicOperatorGidGenerationLast  uint32              = 0x00FFFFFF
	CXAtomicOperatorGidNil             CXAtomicOperatorGid = 0
)

func CXAtomicOperatorGidMake(generation uint32, index uint32) CXAtomicOperatorGid {
	return CXAtomicOperatorGid(uint64(CXAtomicOperatorGidTypeNumber)<<56 | uint64(generation&CXAtomicOperatorGidGenerationLast)<<32 | uint64(index))
}

func CXAtomicOperatorGidReadTypeNumber(gid CXAtomicOperatorGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CXAtomicOperatorGidReadGeneration(gid CXAtomicOperatorGid) uint32 {
	return uint32(uint64(gid)>>32) & CXAtomicOperatorGidGenerationLast
}

func CXAtomicOperatorGidReadIndex(gid CXAtomicOperatorGid) uint32 {
	return uint32(uint64(gid))
}
