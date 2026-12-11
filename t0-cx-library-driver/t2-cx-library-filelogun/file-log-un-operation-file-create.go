package filelogun

import filelogdriver "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filelogdriver"

// FileLogUnOperationFileCreate creates a file that does not exist, in a
// directory that does. Its undo is FileRemove.
type FileLogUnOperationFileCreate struct {
	PathText    filelogdriver.FileLogPathText     `json:"path"`
	CreatedFile filelogdriver.FileLogFileSnapshot `json:"created_file"`
}
