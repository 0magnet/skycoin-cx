package filelogre

import filelogdriver "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filelogdriver"

// FileLogReOperationFileBytesRemove removes RemovedByteCount bytes of a
// file from OffsetIndex.
type FileLogReOperationFileBytesRemove struct {
	PathText         filelogdriver.FileLogPathText `json:"path"`
	OffsetIndex      int                           `json:"offset"`
	RemovedByteCount int                           `json:"removed_byte_count"`
}
