package filelog

// FileLogReOperationFileBytesRemove removes RemovedByteCount bytes of a
// file from OffsetIndex.
type FileLogReOperationFileBytesRemove struct {
	PathText         FileLogPathText `json:"path"`
	OffsetIndex      int             `json:"offset"`
	RemovedByteCount int             `json:"removed_byte_count"`
}
