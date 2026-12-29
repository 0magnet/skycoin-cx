package cxabi

// CxAbiCommandStructVariableBytesDirection says whether bytes follow the fields of a command.
type CxAbiCommandStructVariableBytesDirection uint8

const (
	// CxAbiCommandStructVariableBytesDirectionNone is a command of fixed size.
	CxAbiCommandStructVariableBytesDirectionNone CxAbiCommandStructVariableBytesDirection = iota
	// CxAbiCommandStructVariableBytesDirectionInput bytes go from the program to the host.
	CxAbiCommandStructVariableBytesDirectionInput
	// CxAbiCommandStructVariableBytesDirectionOutput bytes go from the host to the program.
	CxAbiCommandStructVariableBytesDirectionOutput
)
