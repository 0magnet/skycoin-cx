package filelog

// FileLogReOperationFileTextDeltaApply changes the lines of a text file.
type FileLogReOperationFileTextDeltaApply struct {
	PathText FileLogPathText        `json:"path"`
	Hunks    []FileLogTextDeltaHunk `json:"hunks,omitempty"`
}
