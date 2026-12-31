package filelog

// FileLogUnOperationFileBytesAppend adds Bytes at the end of a file.
type FileLogUnOperationFileBytesAppend struct {
	PathText FileLogPathText `json:"path"`
	Bytes    []byte          `json:"bytes,omitempty"`
}
