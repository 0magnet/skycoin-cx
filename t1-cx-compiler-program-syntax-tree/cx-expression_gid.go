package ast

// CXExpressionGid names one CXExpression.
type CXExpressionGid int64

const (
	CXExpressionGidTypeNumber      uint8           = 0x06
	CXExpressionGidGenerationFirst uint32          = 1
	CXExpressionGidGenerationLast  uint32          = 0x00FFFFFF
	CXExpressionGidNil             CXExpressionGid = 0
)

func CXExpressionGidMake(generation uint32, index uint32) CXExpressionGid {
	return CXExpressionGid(uint64(CXExpressionGidTypeNumber)<<56 | uint64(generation&CXExpressionGidGenerationLast)<<32 | uint64(index))
}

func CXExpressionGidReadTypeNumber(gid CXExpressionGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CXExpressionGidReadGeneration(gid CXExpressionGid) uint32 {
	return uint32(uint64(gid)>>32) & CXExpressionGidGenerationLast
}

func CXExpressionGidReadIndex(gid CXExpressionGid) uint32 {
	return uint32(uint64(gid))
}
