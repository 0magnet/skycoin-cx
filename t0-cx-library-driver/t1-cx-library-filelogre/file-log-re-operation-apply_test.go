package filelogre

import (
	"errors"
	"testing"

	filelogdriver "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filelogdriver"
)

// fileLogTestDriver returns a small source tree used by the tests.
func fileLogTestDriver(t testing.TB) *filelogdriver.FileLogFileTreeInMemory {
	t.Helper()
	driver, err := filelogdriver.FileLogFileTreeInMemoryMakeFof(filelogdriver.FileLogFileTree{Entries: map[filelogdriver.FileLogPathText]filelogdriver.FileLogFileTreeNode{
		"/":              {FileLogFileTreeNodeDirectory: true, FileLogFileTreeNodePermissionCode: 0o755},
		"/empty.txt":     {FileLogFileTreeNodePermissionCode: 0o600},
		"/log.bin":       {FileLogFileTreeNodePermissionCode: 0o644, FileLogFileTreeNodeBytes: []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}},
		"/src":           {FileLogFileTreeNodeDirectory: true, FileLogFileTreeNodePermissionCode: 0o755},
		"/src/lib":       {FileLogFileTreeNodeDirectory: true, FileLogFileTreeNodePermissionCode: 0o700},
		"/src/lib/a.txt": {FileLogFileTreeNodePermissionCode: 0o644, FileLogFileTreeNodeBytes: []byte("alpha\nbeta\n")},
		"/src/main.go":   {FileLogFileTreeNodePermissionCode: 0o644, FileLogFileTreeNodeBytes: []byte("package main\n\nfunc main() {\n\tprintln(1)\n}\n")},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return driver
}

func TestFunctionalFileLogReOperationApplyConflictChangesNothing(t *testing.T) {
	cases := []struct {
		testName  string
		operation FileLogReOperation
	}{
		{"FileCreateExists", FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileCreate, FileCreate: FileLogReOperationFileCreate{PathText: "/src/main.go"}}},
		{"FileCreateNoDirectory", FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileCreate, FileCreate: FileLogReOperationFileCreate{PathText: "/nowhere/a.txt"}}},
		{"FileMoveOntoDirectory", FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileMove, FileMove: FileLogReOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib"}}},
		{"FileBytesRemovePastEnd", FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileBytesRemove, FileBytesRemove: FileLogReOperationFileBytesRemove{PathText: "/log.bin", OffsetIndex: 8, RemovedByteCount: 5}}},
		{"FileRemoveMissing", FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileRemove, FileRemove: FileLogReOperationFileRemove{PathText: "/missing.txt"}}},
		{"DirectoryRemoveFile", FileLogReOperation{TypeCode: FileLogReOperationTypeCodeDirectoryRemove, DirectoryRemove: FileLogReOperationDirectoryRemove{PathText: "/log.bin"}}},
	}
	for _, testCase := range cases {
		t.Run(testCase.testName, func(t *testing.T) {
			driver := fileLogTestDriver(t)
			before := driver.FileTreeHashBytes()
			if err := FileLogReOperationApply(driver, testCase.operation); !errors.Is(err, filelogdriver.FileLogOperationConflictError) {
				t.Fatalf("want a conflict, got %v", err)
			}
			if driver.FileTreeHashBytes() != before {
				t.Fatal("a conflicting operation changed the driver")
			}
		})
	}
}

func TestFunctionalFileLogReOperationApplyInvalid(t *testing.T) {
	cases := []FileLogReOperation{
		{},
		{TypeCode: FileLogReOperationTypeCodeFileCreate, FileCreate: FileLogReOperationFileCreate{PathText: "relative.txt"}},
		{TypeCode: FileLogReOperationTypeCodeFileCreate, FileCreate: FileLogReOperationFileCreate{PathText: "/src/../x"}},
		{TypeCode: FileLogReOperationTypeCodeFileModeSet, FileModeSet: FileLogReOperationFileModeSet{PathText: "/log.bin", PermissionCode: 0o10000}},
		{TypeCode: FileLogReOperationTypeCodeDirectoryRemove, DirectoryRemove: FileLogReOperationDirectoryRemove{PathText: "/"}},
		{TypeCode: FileLogReOperationTypeCodeDirectoryCreate, DirectoryCreate: FileLogReOperationDirectoryCreate{PathText: "/d", CreatedDirectory: filelogdriver.FileLogDirectorySnapshot{Entries: []filelogdriver.FileLogDirectoryEntry{{RelativePathText: "a/b"}}}}},
		{TypeCode: FileLogReOperationTypeCodeFileBytesInsert, FileBytesInsert: FileLogReOperationFileBytesInsert{PathText: "/log.bin", OffsetIndex: -1}},
	}
	for caseIndex, operation := range cases {
		driver := fileLogTestDriver(t)
		if err := FileLogReOperationApply(driver, operation); !errors.Is(err, filelogdriver.FileLogOperationInvalidError) {
			t.Errorf("case %d: want invalid, got %v", caseIndex, err)
		}
	}
}
