package filelogun

import filelogdriver "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filelogdriver"

// FileLogUnOperationFileRemove removes a file. RemovedFile keeps its content
// and permission. Its undo is FileCreate.
type FileLogUnOperationFileRemove struct {
	PathText    filelogdriver.FileLogPathText     `json:"path"`
	RemovedFile filelogdriver.FileLogFileSnapshot `json:"removed_file"`
}
