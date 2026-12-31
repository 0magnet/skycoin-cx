package filelog

// FileLogUnOperationFileCreate creates a file that does not exist, in a
// directory that does. Its undo is FileRemove.
type FileLogUnOperationFileCreate struct {
	PathText    FileLogPathText     `json:"path"`
	CreatedFile FileLogFileSnapshot `json:"created_file"`
}
