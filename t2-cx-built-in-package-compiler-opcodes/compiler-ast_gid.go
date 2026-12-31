package compileropcodes

// CompilerAstGid names one CompilerAst.
type CompilerAstGid int64

const (
	CompilerAstGidTypeNumber      uint8          = 0x44
	CompilerAstGidGenerationFirst uint32         = 1
	CompilerAstGidGenerationLast  uint32         = 0x00FFFFFF
	CompilerAstGidNil             CompilerAstGid = 0
)

func CompilerAstGidMake(generation uint32, index uint32) CompilerAstGid {
	return CompilerAstGid(uint64(CompilerAstGidTypeNumber)<<56 | uint64(generation&CompilerAstGidGenerationLast)<<32 | uint64(index))
}

func CompilerAstGidReadTypeNumber(gid CompilerAstGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CompilerAstGidReadGeneration(gid CompilerAstGid) uint32 {
	return uint32(uint64(gid)>>32) & CompilerAstGidGenerationLast
}

func CompilerAstGidReadIndex(gid CompilerAstGid) uint32 {
	return uint32(uint64(gid))
}
