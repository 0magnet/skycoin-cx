package cxabi

// cxAbiString is one stored string. A reference count of 0 is a free row.
type cxAbiString struct {
	cxAbiStringText           []byte
	cxAbiStringHash           uint32
	cxAbiStringGeneration     uint32
	cxAbiStringReferenceCount uint32
	// cxAbiStringNext is the next row of the bucket or the free list plus 1.
	cxAbiStringNext int32
}
