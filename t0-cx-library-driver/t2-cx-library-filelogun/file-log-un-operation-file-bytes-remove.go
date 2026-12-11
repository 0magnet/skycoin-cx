package filelogun

import filelogdriver "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filelogdriver"

// FileLogUnOperationFileBytesRemove removes RemovedBytes from a file at
// OffsetIndex, and keeps them for the undo.
type FileLogUnOperationFileBytesRemove struct {
	PathText     filelogdriver.FileLogPathText `json:"path"`
	OffsetIndex  int                           `json:"offset"`
	RemovedBytes []byte                        `json:"removed_bytes,omitempty"`
}
