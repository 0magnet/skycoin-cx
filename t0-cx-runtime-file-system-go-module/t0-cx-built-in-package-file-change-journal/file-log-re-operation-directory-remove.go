package filelog

// FileLogReOperationDirectoryRemove removes a directory and everything
// below it.
type FileLogReOperationDirectoryRemove struct {
	PathText FileLogPathText `json:"path"`
}
