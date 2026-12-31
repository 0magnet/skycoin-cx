package filelog

// FileLogUnOperationFileBytesRemove removes RemovedBytes from a file at
// OffsetIndex, and keeps them for the undo.
type FileLogUnOperationFileBytesRemove struct {
	PathText     FileLogPathText `json:"path"`
	OffsetIndex  int             `json:"offset"`
	RemovedBytes []byte          `json:"removed_bytes,omitempty"`
}
