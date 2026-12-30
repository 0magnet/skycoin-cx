package ast

// CXProgramGid names one CXProgram.
type CXProgramGid int64

const (
	CXProgramGidTypeNumber      uint8        = 0x01
	CXProgramGidGenerationFirst uint32       = 1
	CXProgramGidGenerationLast  uint32       = 0x00FFFFFF
	CXProgramGidNil             CXProgramGid = 0
)

func CXProgramGidMake(generation uint32, index uint32) CXProgramGid {
	return CXProgramGid(uint64(CXProgramGidTypeNumber)<<56 | uint64(generation&CXProgramGidGenerationLast)<<32 | uint64(index))
}

func CXProgramGidReadTypeNumber(gid CXProgramGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CXProgramGidReadGeneration(gid CXProgramGid) uint32 {
	return uint32(uint64(gid)>>32) & CXProgramGidGenerationLast
}

func CXProgramGidReadIndex(gid CXProgramGid) uint32 {
	return uint32(uint64(gid))
}
