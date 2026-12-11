package filelogun

import filelogdriver "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filelogdriver"

// FileLogUnOperationFileBytesAppend adds Bytes at the end of a file.
type FileLogUnOperationFileBytesAppend struct {
	PathText filelogdriver.FileLogPathText `json:"path"`
	Bytes    []byte                        `json:"bytes,omitempty"`
}
