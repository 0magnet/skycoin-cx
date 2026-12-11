package filelogre

import filelogdriver "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filelogdriver"

// FileLogReOperationFileCreate creates a file that does not exist, in a
// directory that does.
type FileLogReOperationFileCreate struct {
	PathText    filelogdriver.FileLogPathText     `json:"path"`
	CreatedFile filelogdriver.FileLogFileSnapshot `json:"created_file"`
}
