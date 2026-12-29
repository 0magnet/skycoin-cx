package cxabi

// CxAbiFileAccessCode is what the command that opened a file allows, 0 for a free row.
type CxAbiFileAccessCode uint8

const (
	CxAbiFileAccessCodeRead CxAbiFileAccessCode = iota + 1
	CxAbiFileAccessCodeWrite
	CxAbiFileAccessCodeAppend
	// CxAbiFileAccessCodeReadWrite allows both commands on one file.
	CxAbiFileAccessCodeReadWrite
)
