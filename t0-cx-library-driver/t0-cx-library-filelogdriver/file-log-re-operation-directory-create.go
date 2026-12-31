package filelog

// FileLogReOperationDirectoryCreate creates a directory that does not
// exist, with the entries of CreatedDirectory below it, usually none.
type FileLogReOperationDirectoryCreate struct {
	PathText         FileLogPathText          `json:"path"`
	CreatedDirectory FileLogDirectorySnapshot `json:"created_directory"`
}
