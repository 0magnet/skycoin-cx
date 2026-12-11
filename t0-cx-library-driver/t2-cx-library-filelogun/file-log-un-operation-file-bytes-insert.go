package filelogun

import filelogdriver "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filelogdriver"

// FileLogUnOperationFileBytesInsert puts Bytes into a file before the byte
// at OffsetIndex, or at the end when OffsetIndex is the file length.
type FileLogUnOperationFileBytesInsert struct {
	PathText    filelogdriver.FileLogPathText `json:"path"`
	OffsetIndex int                           `json:"offset"`
	Bytes       []byte                        `json:"bytes,omitempty"`
}
