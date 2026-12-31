package filelog

// FileLogUnOperationFileModeSet sets the permission of a file or directory.
// PreviousPermissionCode keeps the old one.
type FileLogUnOperationFileModeSet struct {
	PathText               FileLogPathText       `json:"path"`
	PermissionCode         FileLogPermissionCode `json:"permission_code"`
	PreviousPermissionCode FileLogPermissionCode `json:"previous_permission_code"`
}
