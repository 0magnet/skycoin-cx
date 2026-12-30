package ir

// CxIrImageGid names one CxIrImage.
type CxIrImageGid int64

const (
	CxIrImageGidTypeNumber      uint8        = 0x43
	CxIrImageGidGenerationFirst uint32       = 1
	CxIrImageGidGenerationLast  uint32       = 0x00FFFFFF
	CxIrImageGidNil             CxIrImageGid = 0
)

func CxIrImageGidMake(generation uint32, index uint32) CxIrImageGid {
	return CxIrImageGid(uint64(CxIrImageGidTypeNumber)<<56 | uint64(generation&CxIrImageGidGenerationLast)<<32 | uint64(index))
}

func CxIrImageGidReadTypeNumber(gid CxIrImageGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CxIrImageGidReadGeneration(gid CxIrImageGid) uint32 {
	return uint32(uint64(gid)>>32) & CxIrImageGidGenerationLast
}

func CxIrImageGidReadIndex(gid CxIrImageGid) uint32 {
	return uint32(uint64(gid))
}
