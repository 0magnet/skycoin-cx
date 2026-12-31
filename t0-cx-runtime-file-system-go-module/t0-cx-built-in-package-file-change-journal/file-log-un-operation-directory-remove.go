package filelog

// FileLogUnOperationDirectoryRemove removes a directory and everything
// below it. RemovedDirectory keeps that tree.
type FileLogUnOperationDirectoryRemove struct {
	PathText         FileLogPathText          `json:"path"`
	RemovedDirectory FileLogDirectorySnapshot `json:"removed_directory"`
}
