package filelog

// FileLogReOperationFileModeSet sets the permission of a file or directory.
type FileLogReOperationFileModeSet struct {
	PathText       FileLogPathText       `json:"path"`
	PermissionCode FileLogPermissionCode `json:"permission_code"`
}
