package ast

// CXPackageGid names one CXPackage.
type CXPackageGid int64

const (
	CXPackageGidTypeNumber      uint8        = 0x02
	CXPackageGidGenerationFirst uint32       = 1
	CXPackageGidGenerationLast  uint32       = 0x00FFFFFF
	CXPackageGidNil             CXPackageGid = 0
)

func CXPackageGidMake(generation uint32, index uint32) CXPackageGid {
	return CXPackageGid(uint64(CXPackageGidTypeNumber)<<56 | uint64(generation&CXPackageGidGenerationLast)<<32 | uint64(index))
}

func CXPackageGidReadTypeNumber(gid CXPackageGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CXPackageGidReadGeneration(gid CXPackageGid) uint32 {
	return uint32(uint64(gid)>>32) & CXPackageGidGenerationLast
}

func CXPackageGidReadIndex(gid CXPackageGid) uint32 {
	return uint32(uint64(gid))
}
