package filelogre

import filelogdriver "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filelogdriver"

// FileLogReOperationFileRemove removes a file.
type FileLogReOperationFileRemove struct {
	PathText filelogdriver.FileLogPathText `json:"path"`
}
