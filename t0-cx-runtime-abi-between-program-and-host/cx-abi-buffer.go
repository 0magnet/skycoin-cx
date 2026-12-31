package cxabi

// cxAbiBuffer is one buffer. A reference count of 0 is a free row.
type cxAbiBuffer struct {
	cxAbiBufferAddress        int
	cxAbiBufferSizeBytes      int
	cxAbiBufferGeneration     uint32
	cxAbiBufferReferenceCount uint32
}
