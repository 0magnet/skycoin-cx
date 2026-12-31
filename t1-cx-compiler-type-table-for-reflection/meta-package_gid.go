package reflecttable

// MetaPackageGid names one MetaPackage.
type MetaPackageGid int64

const (
	MetaPackageGidTypeNumber      uint8          = 0x42
	MetaPackageGidGenerationFirst uint32         = 1
	MetaPackageGidGenerationLast  uint32         = 0x00FFFFFF
	MetaPackageGidNil             MetaPackageGid = 0
)

func MetaPackageGidMake(generation uint32, index uint32) MetaPackageGid {
	return MetaPackageGid(uint64(MetaPackageGidTypeNumber)<<56 | uint64(generation&MetaPackageGidGenerationLast)<<32 | uint64(index))
}

func MetaPackageGidReadTypeNumber(gid MetaPackageGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func MetaPackageGidReadGeneration(gid MetaPackageGid) uint32 {
	return uint32(uint64(gid)>>32) & MetaPackageGidGenerationLast
}

func MetaPackageGidReadIndex(gid MetaPackageGid) uint32 {
	return uint32(uint64(gid))
}
