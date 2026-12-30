package ast

// SourceFileGid names one SourceFile.
type SourceFileGid int64

const (
	SourceFileGidTypeNumber      uint8         = 0x10
	SourceFileGidGenerationFirst uint32        = 1
	SourceFileGidGenerationLast  uint32        = 0x00FFFFFF
	SourceFileGidNil             SourceFileGid = 0
)

func SourceFileGidMake(generation uint32, index uint32) SourceFileGid {
	return SourceFileGid(uint64(SourceFileGidTypeNumber)<<56 | uint64(generation&SourceFileGidGenerationLast)<<32 | uint64(index))
}

func SourceFileGidReadTypeNumber(gid SourceFileGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func SourceFileGidReadGeneration(gid SourceFileGid) uint32 {
	return uint32(uint64(gid)>>32) & SourceFileGidGenerationLast
}

func SourceFileGidReadIndex(gid SourceFileGid) uint32 {
	return uint32(uint64(gid))
}
