//go:build !tinygo

package sandboxfiles

import (
	"os"

	sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"
)

// SandboxRootDirectory is the directory every program path resolves in. With
// Go it is an os.Root, which keeps every path and symlink inside it.
type SandboxRootDirectory = os.Root

func rootDirectoryOpen(dir string) (*SandboxRootDirectory, error) {
	return os.OpenRoot(dir)
}

// rootFileOpen opens programPath in root with flag and perm, as os.OpenFile does.
func rootFileOpen(root *SandboxRootDirectory, programPath sandbox.FileSystemPathText, flag int, perm os.FileMode) (*os.File, error) {
	return root.OpenFile(string(programPath), flag, perm)
}

// rootDirectoryTreeCreate creates the directory programPath in root and every
// missing directory above it, as os.MkdirAll does.
func rootDirectoryTreeCreate(root *SandboxRootDirectory, programPath sandbox.FileSystemPathText) error {
	return root.MkdirAll(string(programPath), 0o777)
}

// rootDirectoryTreeRemove removes programPath in root and everything below it, as
// os.RemoveAll does. A symlink is removed itself, never what it points to.
func rootDirectoryTreeRemove(root *SandboxRootDirectory, programPath sandbox.FileSystemPathText) error {
	return root.RemoveAll(string(programPath))
}

// rootDirectoryEntriesRead returns the entries of the directory programPath
// in root.
func rootDirectoryEntriesRead(root *SandboxRootDirectory, programPath sandbox.FileSystemPathText) ([]os.DirEntry, error) {
	directory, err := root.Open(string(programPath))
	if err != nil {
		return nil, err
	}
	entries, readError := directory.ReadDir(-1)
	if closeError := directory.Close(); readError == nil {
		readError = closeError
	}
	return entries, readError
}
