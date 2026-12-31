package filelog

import (
	"errors"
	"testing"
)

func fileLogTestSmallTree(t testing.TB) *FileLogFileTreeInMemory {
	t.Helper()
	driver, err := FileLogFileTreeInMemoryMakeFof(FileLogFileTree{Entries: map[FileLogPathText]FileLogFileTreeNode{
		"/":          {FileLogFileTreeNodeDirectory: true, FileLogFileTreeNodePermissionCode: 0o755},
		"/log.bin":   {FileLogFileTreeNodePermissionCode: 0o644, FileLogFileTreeNodeBytes: []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}},
		"/src":       {FileLogFileTreeNodeDirectory: true, FileLogFileTreeNodePermissionCode: 0o755},
		"/src/a.txt": {FileLogFileTreeNodePermissionCode: 0o644, FileLogFileTreeNodeBytes: []byte("alpha\n")},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return driver
}

func TestFunctionalFileLogDriverWriteInvalid(t *testing.T) {
	cases := map[string]func(driver *FileLogFileTreeInMemory) error{
		"FileCreateRelative": func(driver *FileLogFileTreeInMemory) error {
			return driver.FileCreate("relative.txt", FileLogFileSnapshot{})
		},
		"FileCreateUnclean": func(driver *FileLogFileTreeInMemory) error {
			return driver.FileCreate("/src/../x", FileLogFileSnapshot{})
		},
		"FileMoveOntoItself": func(driver *FileLogFileTreeInMemory) error { return driver.FileMove("/log.bin", "/log.bin") },
		"PermissionRange": func(driver *FileLogFileTreeInMemory) error {
			return driver.FileLogFileTreeInMemoryPermissionCodeSetFon("/log.bin", 0o10000)
		},
		"DirectoryRemoveRoot": func(driver *FileLogFileTreeInMemory) error { return driver.DirectoryRemove("/") },
		"DirectoryCreateOrphanEntry": func(driver *FileLogFileTreeInMemory) error {
			return driver.DirectoryCreate("/d", FileLogDirectorySnapshot{Entries: []FileLogDirectoryEntry{{RelativePathText: "a/b"}}})
		},
		"FileBytesInsertNegative": func(driver *FileLogFileTreeInMemory) error { return driver.FileBytesInsert("/log.bin", -1, nil) },
		"FileBytesRemoveNegative": func(driver *FileLogFileTreeInMemory) error { return driver.FileBytesRemove("/log.bin", 0, -1) },
	}
	for caseName, write := range cases {
		driver := fileLogTestSmallTree(t)
		before := driver.FileTreeHashBytes()
		if err := write(driver); !errors.Is(err, FileLogOperationInvalidError) {
			t.Errorf("%s: want invalid, got %v", caseName, err)
		}
		if driver.FileTreeHashBytes() != before {
			t.Errorf("%s: an invalid write changed the driver", caseName)
		}
	}
}

func TestFunctionalFileLogDriverWriteConflict(t *testing.T) {
	cases := map[string]func(driver *FileLogFileTreeInMemory) error{
		"FileCreateExists": func(driver *FileLogFileTreeInMemory) error {
			return driver.FileCreate("/log.bin", FileLogFileSnapshot{})
		},
		"FileCreateNoDirectory": func(driver *FileLogFileTreeInMemory) error {
			return driver.FileCreate("/nowhere/a.txt", FileLogFileSnapshot{})
		},
		"FileMoveOntoDirectory":  func(driver *FileLogFileTreeInMemory) error { return driver.FileMove("/log.bin", "/src") },
		"FileBytesRemovePastEnd": func(driver *FileLogFileTreeInMemory) error { return driver.FileBytesRemove("/log.bin", 8, 5) },
		"FileRemoveDirectory":    func(driver *FileLogFileTreeInMemory) error { return driver.FileRemove("/src") },
		"DirectoryRemoveFile":    func(driver *FileLogFileTreeInMemory) error { return driver.DirectoryRemove("/log.bin") },
	}
	for caseName, write := range cases {
		driver := fileLogTestSmallTree(t)
		before := driver.FileTreeHashBytes()
		if err := write(driver); !errors.Is(err, FileLogOperationConflictError) {
			t.Errorf("%s: want a conflict, got %v", caseName, err)
		}
		if driver.FileTreeHashBytes() != before {
			t.Errorf("%s: a conflicting write changed the driver", caseName)
		}
	}
}
