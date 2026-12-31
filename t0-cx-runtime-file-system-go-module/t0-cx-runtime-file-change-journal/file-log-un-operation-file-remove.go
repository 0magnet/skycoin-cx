package filelog

// FileLogUnOperationFileRemove removes a file. RemovedFile keeps its content
// and permission. Its undo is FileCreate.
type FileLogUnOperationFileRemove struct {
	PathText    FileLogPathText     `json:"path"`
	RemovedFile FileLogFileSnapshot `json:"removed_file"`
}
