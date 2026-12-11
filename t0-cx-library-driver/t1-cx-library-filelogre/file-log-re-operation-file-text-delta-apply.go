package filelogre

import filelogdriver "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filelogdriver"

// FileLogReOperationFileTextDeltaApply changes the lines of a text file.
type FileLogReOperationFileTextDeltaApply struct {
	PathText filelogdriver.FileLogPathText `json:"path"`
	Hunks    []FileLogTextDeltaHunk        `json:"hunks,omitempty"`
}
