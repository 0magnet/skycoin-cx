package filelogre

import filelogdriver "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filelogdriver"

// FileLogReOperationDirectoryCreate creates a directory that does not
// exist, with the entries of CreatedDirectory below it, usually none.
type FileLogReOperationDirectoryCreate struct {
	PathText         filelogdriver.FileLogPathText          `json:"path"`
	CreatedDirectory filelogdriver.FileLogDirectorySnapshot `json:"created_directory"`
}
