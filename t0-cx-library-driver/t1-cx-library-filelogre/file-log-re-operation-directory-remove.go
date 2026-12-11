package filelogre

import filelogdriver "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filelogdriver"

// FileLogReOperationDirectoryRemove removes a directory and everything
// below it.
type FileLogReOperationDirectoryRemove struct {
	PathText filelogdriver.FileLogPathText `json:"path"`
}
