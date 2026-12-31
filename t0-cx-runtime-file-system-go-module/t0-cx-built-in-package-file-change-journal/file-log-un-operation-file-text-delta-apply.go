package filelog

import ()

// FileLogUnOperationFileTextDeltaApply changes the lines of a text file.
// The hunks hold the removed lines, so its undo swaps them with the added.
type FileLogUnOperationFileTextDeltaApply struct {
	PathText FileLogPathText        `json:"path"`
	Hunks    []FileLogTextDeltaHunk `json:"hunks,omitempty"`
}
