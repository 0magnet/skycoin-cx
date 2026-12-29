package cxabi

// cxAbiFile is one open file. cxAbiFileResource is the number the host
// gave it.
type cxAbiFile struct {
	cxAbiFileResource   int64
	cxAbiFileGeneration uint32
	cxAbiFileAccess     CxAbiFileAccessCode
}
