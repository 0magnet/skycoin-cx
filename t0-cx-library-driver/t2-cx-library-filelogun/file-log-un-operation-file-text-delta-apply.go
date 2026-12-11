package filelogun

import (
	filelogdriver "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filelogdriver"
	filelogre "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-library-filelogre"
)

// FileLogUnOperationFileTextDeltaApply changes the lines of a text file.
// The hunks hold the removed lines, so its undo swaps them with the added.
type FileLogUnOperationFileTextDeltaApply struct {
	PathText filelogdriver.FileLogPathText    `json:"path"`
	Hunks    []filelogre.FileLogTextDeltaHunk `json:"hunks,omitempty"`
}
