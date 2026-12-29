package cxabi

// cxAbiOsFileDescriptor is one open file. cxAbiOsFileDescriptorResource is the number the host
// gave it.
type cxAbiOsFileDescriptor struct {
	cxAbiOsFileDescriptorResource   int64
	cxAbiOsFileDescriptorGeneration uint32
	cxAbiOsFileDescriptorAccess     CxAbiOsFileDescriptorAccessCode
}
