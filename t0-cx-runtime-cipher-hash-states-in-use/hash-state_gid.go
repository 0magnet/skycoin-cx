package cipherstate

// HashStateGid names one HashState.
type HashStateGid int64

const (
	HashStateGidTypeNumber      uint8        = 0x24
	HashStateGidGenerationFirst uint32       = 1
	HashStateGidGenerationLast  uint32       = 0x00FFFFFF
	HashStateGidNil             HashStateGid = 0
)

func HashStateGidMake(generation uint32, index uint32) HashStateGid {
	return HashStateGid(uint64(HashStateGidTypeNumber)<<56 | uint64(generation&HashStateGidGenerationLast)<<32 | uint64(index))
}

func HashStateGidReadTypeNumber(gid HashStateGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func HashStateGidReadGeneration(gid HashStateGid) uint32 {
	return uint32(uint64(gid)>>32) & HashStateGidGenerationLast
}

func HashStateGidReadIndex(gid HashStateGid) uint32 {
	return uint32(uint64(gid))
}
