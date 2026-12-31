package filelog

// FileLogReOperationFileRemove removes a file.
type FileLogReOperationFileRemove struct {
	PathText FileLogPathText `json:"path"`
}
