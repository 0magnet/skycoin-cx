package filelog

// FileLogReOperationFileBytesAppend adds Bytes at the end of a file.
type FileLogReOperationFileBytesAppend struct {
	PathText FileLogPathText `json:"path"`
	Bytes    []byte          `json:"bytes,omitempty"`
}
