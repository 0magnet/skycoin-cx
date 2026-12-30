package ir

// CxIrImageNameGid names one CxIrImageName.
type CxIrImageNameGid int64

const (
	CxIrImageNameGidTypeNumber      uint8            = 0x12
	CxIrImageNameGidGenerationFirst uint32           = 1
	CxIrImageNameGidGenerationLast  uint32           = 0x00FFFFFF
	CxIrImageNameGidNil             CxIrImageNameGid = 0
)

func CxIrImageNameGidMake(generation uint32, index uint32) CxIrImageNameGid {
	return CxIrImageNameGid(uint64(CxIrImageNameGidTypeNumber)<<56 | uint64(generation&CxIrImageNameGidGenerationLast)<<32 | uint64(index))
}

func CxIrImageNameGidReadTypeNumber(gid CxIrImageNameGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CxIrImageNameGidReadGeneration(gid CxIrImageNameGid) uint32 {
	return uint32(uint64(gid)>>32) & CxIrImageNameGidGenerationLast
}

func CxIrImageNameGidReadIndex(gid CxIrImageNameGid) uint32 {
	return uint32(uint64(gid))
}
