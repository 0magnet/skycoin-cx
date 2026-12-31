package cxabi

import "io"

// CxAbiHostStandardInputReader is a CxAbiHostStandardInput that reads from a reader of Go.
type CxAbiHostStandardInputReader struct {
	// CxAbiHostStandardInputReaderOf returns the reader at each command, as a run gets its
	// input after its host. A nil reader is an empty input.
	CxAbiHostStandardInputReaderOf func() io.Reader
}

// CxAbiHostStandardInputBytesReadFon gives the bytes before an error first. The next call
// gives the error.
func (input CxAbiHostStandardInputReader) CxAbiHostStandardInputBytesReadFon(target []byte) (int64, CxAbiCommandStructErrorCode) {
	reader := input.CxAbiHostStandardInputReaderOf()
	if reader == nil || len(target) == 0 {
		return 0, CxAbiCommandStructErrorCodeNone
	}
	count, err := io.ReadAtLeast(reader, target, 1)
	if err != nil && err != io.EOF {
		return 0, CxAbiCommandStructErrorCodeStandardInputReadFailed
	}
	return int64(count), CxAbiCommandStructErrorCodeNone
}
