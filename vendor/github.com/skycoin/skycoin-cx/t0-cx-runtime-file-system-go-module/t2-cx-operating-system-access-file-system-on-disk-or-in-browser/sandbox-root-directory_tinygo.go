//go:build tinygo

package sandboxfiles

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"
)

// SandboxRootDirectory is the directory every program path resolves in.
// TinyGo has no os.Root, so this one checks the path in Go before the call:
// a path must be local and no part of it may be a symlink. A symlink made
// between the check and the call is not caught, which os.Root catches.
type SandboxRootDirectory struct {
	sandboxRootDirectoryDirectory string
}

// rootEscape is the error os.Root gives for a path that
// leaves the root, so sandbox.FileErrorWrap maps it the same way.
var rootEscape = errors.New(sandbox.FileSystemPathEscapeText)

func rootDirectoryOpen(dir string) (*SandboxRootDirectory, error) {
	stat, err := os.Stat(dir)
	if err != nil {
		return nil, err
	}
	if !stat.IsDir() {
		return nil, &fs.PathError{Op: "openat", Path: dir, Err: syscall.ENOTDIR}
	}
	return &SandboxRootDirectory{sandboxRootDirectoryDirectory: dir}, nil
}

// Name returns the directory as it was opened, as os.Root.Name does.
func (root *SandboxRootDirectory) Name() string {
	return root.sandboxRootDirectoryDirectory
}

// Close does nothing, the root holds no descriptor.
func (root *SandboxRootDirectory) Close() error {
	return nil
}

// pathResolve returns programPath joined to the root, refusing a path that is
// not local or that passes through a symlink. Remove passes lastSymlinkAllowed,
// as it removes a symlink itself and never what it points to.
func (root *SandboxRootDirectory) pathResolve(operation string, programPath sandbox.FileSystemPathText, lastSymlinkAllowed bool) (string, error) {
	if !filepath.IsLocal(string(programPath)) {
		return "", &fs.PathError{Op: operation, Path: string(programPath), Err: rootEscape}
	}
	resolved := root.sandboxRootDirectoryDirectory
	parts := strings.Split(filepath.Clean(string(programPath)), string(filepath.Separator))
	for i, part := range parts {
		resolved = filepath.Join(resolved, part)
		stat, err := os.Lstat(resolved)
		if err != nil {
			break
		}
		if stat.Mode()&fs.ModeSymlink != 0 && !(lastSymlinkAllowed && i == len(parts)-1) {
			return "", &fs.PathError{Op: operation, Path: string(programPath), Err: rootEscape}
		}
	}
	return filepath.Join(root.sandboxRootDirectoryDirectory, string(programPath)), nil
}

// Open opens programPath in the root for reading.
func (root *SandboxRootDirectory) Open(programPath string) (*os.File, error) {
	return rootFileOpen(root, sandbox.FileSystemPathText(programPath), os.O_RDONLY, 0)
}

// Create creates or truncates programPath in the root.
func (root *SandboxRootDirectory) Create(programPath string) (*os.File, error) {
	return rootFileOpen(root, sandbox.FileSystemPathText(programPath), os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o666)
}

// rootFileOpen opens programPath in root with flag and perm, as os.OpenFile
// does.
func rootFileOpen(root *SandboxRootDirectory, programPath sandbox.FileSystemPathText, flag int, perm os.FileMode) (*os.File, error) {
	path, err := root.pathResolve("openat", programPath, false)
	if err != nil {
		return nil, err
	}
	return os.OpenFile(path, flag, perm)
}

// Remove removes programPath in the root, a file or an empty directory.
func (root *SandboxRootDirectory) Remove(programPath string) error {
	path, err := root.pathResolve("removeat", sandbox.FileSystemPathText(programPath), true)
	if err != nil {
		return err
	}
	return os.Remove(path)
}

// rootDirectoryTreeCreate creates the directory programPath in root and every
// missing directory above it, as os.MkdirAll does.
func rootDirectoryTreeCreate(root *SandboxRootDirectory, programPath sandbox.FileSystemPathText) error {
	path, err := root.pathResolve("mkdirat", programPath, false)
	if err != nil {
		return err
	}
	return os.MkdirAll(path, 0o777)
}

// rootDirectoryTreeRemove removes programPath in root and everything below it, as
// os.RemoveAll does. A symlink is removed itself, never what it points to.
func rootDirectoryTreeRemove(root *SandboxRootDirectory, programPath sandbox.FileSystemPathText) error {
	path, err := root.pathResolve("removeat", programPath, true)
	if err != nil {
		return err
	}
	return os.RemoveAll(path)
}

// rootDirectoryEntriesRead returns the entries of the directory programPath
// in root.
func rootDirectoryEntriesRead(root *SandboxRootDirectory, programPath sandbox.FileSystemPathText) ([]os.DirEntry, error) {
	path, err := root.pathResolve("openat", programPath, false)
	if err != nil {
		return nil, err
	}
	return os.ReadDir(path)
}
