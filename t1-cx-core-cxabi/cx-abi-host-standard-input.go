package cxabi

// CxAbiHostStandardInput gives a host the standard input of the program.
type CxAbiHostStandardInput interface {
	// CxAbiHostStandardInputBytesReadFon waits until there is at least one byte and writes to
	// target those that are there. 0 bytes without an error is the end of the input.
	CxAbiHostStandardInputBytesReadFon(target []byte) (int64, CxAbiCommandStructErrorCode)
}
