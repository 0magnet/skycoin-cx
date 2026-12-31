// Package filelog holds a file tree in memory, changes it by primitive file operations and
// records these as Re operations, which can be repeated, or as Un operations, which can be
// repeated and undone.
// Each primitive file operation changes nothing when it fails.
package filelog

// FileLogFileTreeInMemory holds a file tree in memory and changes it by primitive
// operations. It owns the tree's byte slices and copies them in and out.
type FileLogFileTreeInMemory struct {
	fileTree FileLogFileTree
}
