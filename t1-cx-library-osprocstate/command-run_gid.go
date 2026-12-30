package osprocstate

// CommandRunGid names one CommandRun.
type CommandRunGid int64

const (
	CommandRunGidTypeNumber      uint8         = 0x20
	CommandRunGidGenerationFirst uint32        = 1
	CommandRunGidGenerationLast  uint32        = 0x00FFFFFF
	CommandRunGidNil             CommandRunGid = 0
)

func CommandRunGidMake(generation uint32, index uint32) CommandRunGid {
	return CommandRunGid(uint64(CommandRunGidTypeNumber)<<56 | uint64(generation&CommandRunGidGenerationLast)<<32 | uint64(index))
}

func CommandRunGidReadTypeNumber(gid CommandRunGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CommandRunGidReadGeneration(gid CommandRunGid) uint32 {
	return uint32(uint64(gid)>>32) & CommandRunGidGenerationLast
}

func CommandRunGidReadIndex(gid CommandRunGid) uint32 {
	return uint32(uint64(gid))
}
