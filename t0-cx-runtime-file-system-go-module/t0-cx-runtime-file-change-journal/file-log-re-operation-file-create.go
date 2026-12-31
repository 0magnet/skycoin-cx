package filelog

// FileLogReOperationFileCreate creates a file that does not exist, in a
// directory that does.
type FileLogReOperationFileCreate struct {
	PathText    FileLogPathText     `json:"path"`
	CreatedFile FileLogFileSnapshot `json:"created_file"`
}
