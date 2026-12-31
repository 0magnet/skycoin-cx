package filelog

// FileLogReOperationFileMove moves a file, replacing a file at the target.
type FileLogReOperationFileMove struct {
	SourcePathText FileLogPathText `json:"source_path"`
	TargetPathText FileLogPathText `json:"target_path"`
}
