package cxabi

// CxAbiOsFileDescriptorAccessCode is what the command that opened a file allows, 0 for a free row.
type CxAbiOsFileDescriptorAccessCode uint8

const (
	CxAbiOsFileDescriptorAccessCodeRead CxAbiOsFileDescriptorAccessCode = iota + 1
	CxAbiOsFileDescriptorAccessCodeWrite
	CxAbiOsFileDescriptorAccessCodeAppend
	// CxAbiOsFileDescriptorAccessCodeReadWrite allows both commands on one file.
	CxAbiOsFileDescriptorAccessCodeReadWrite
)
