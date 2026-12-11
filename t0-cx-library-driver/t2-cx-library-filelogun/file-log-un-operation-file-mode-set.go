package filelogun

import filelogdriver "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filelogdriver"

// FileLogUnOperationFileModeSet sets the permission of a file or directory.
// PreviousPermissionCode keeps the old one.
type FileLogUnOperationFileModeSet struct {
	PathText               filelogdriver.FileLogPathText       `json:"path"`
	PermissionCode         filelogdriver.FileLogPermissionCode `json:"permission_code"`
	PreviousPermissionCode filelogdriver.FileLogPermissionCode `json:"previous_permission_code"`
}
