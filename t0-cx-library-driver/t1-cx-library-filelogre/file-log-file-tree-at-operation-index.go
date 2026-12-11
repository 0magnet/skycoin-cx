package filelogre

import filelogdriver "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filelogdriver"

// FileLogFileTreeAtOperationIndex is the whole file tree after the
// operations before OperationIndex, so replay starts at OperationIndex.
type FileLogFileTreeAtOperationIndex struct {
	OperationIndex int                           `json:"operation_index"`
	FileTree       filelogdriver.FileLogFileTree `json:"file_tree"`
}
