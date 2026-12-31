package cxabi

// CxAbiOsFileDescriptorGid names one CxAbiOsFileDescriptor.
type CxAbiOsFileDescriptorGid int64

const (
	CxAbiOsFileDescriptorGidTypeNumber      uint8                    = 0x23
	CxAbiOsFileDescriptorGidGenerationFirst uint32                   = 1
	CxAbiOsFileDescriptorGidGenerationLast  uint32                   = 0x00FFFFFF
	CxAbiOsFileDescriptorGidNil             CxAbiOsFileDescriptorGid = 0
)

func CxAbiOsFileDescriptorGidMake(generation uint32, index uint32) CxAbiOsFileDescriptorGid {
	return CxAbiOsFileDescriptorGid(uint64(CxAbiOsFileDescriptorGidTypeNumber)<<56 | uint64(generation&CxAbiOsFileDescriptorGidGenerationLast)<<32 | uint64(index))
}

func CxAbiOsFileDescriptorGidReadTypeNumber(gid CxAbiOsFileDescriptorGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CxAbiOsFileDescriptorGidReadGeneration(gid CxAbiOsFileDescriptorGid) uint32 {
	return uint32(uint64(gid)>>32) & CxAbiOsFileDescriptorGidGenerationLast
}

func CxAbiOsFileDescriptorGidReadIndex(gid CxAbiOsFileDescriptorGid) uint32 {
	return uint32(uint64(gid))
}
