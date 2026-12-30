package filelogdriver

// FileLogFileTreeNode is a file or a directory of a FileLogFileTree.
// Bytes is empty for a directory.
type FileLogFileTreeNode struct {
	FileLogFileTreeNodeDirectory      bool                  `json:"directory,omitempty"`
	FileLogFileTreeNodePermissionCode FileLogPermissionCode `json:"permission_code"`
	FileLogFileTreeNodeBytes          []byte                `json:"bytes,omitempty"`
}
