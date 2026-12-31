package filelog

import (
	"errors"
	"testing"
)

// fileLogTestDifferenceApply applies the difference of fromTree and toTree
// to fromTree, fails unless it gives toTree, and returns the operations.
func fileLogTestDifferenceApply(t *testing.T, fromTree, toTree FileLogFileTree) []FileLogReOperation {
	t.Helper()
	sequence, err := FileLogReOperationSequenceDifferenceCompute(fromTree, toTree)
	if err != nil {
		t.Fatal(err)
	}
	driver, err := FileLogFileTreeInMemoryMakeFof(fromTree)
	if err != nil {
		t.Fatal(err)
	}
	for operationIndex, operation := range sequence.Operations {
		if err := FileLogReOperationApply(driver, operation); err != nil {
			t.Fatalf("operation %d %v: %v", operationIndex, operation.TypeCode, err)
		}
	}
	toDriver, err := FileLogFileTreeInMemoryMakeFof(toTree)
	if err != nil {
		t.Fatal(err)
	}
	if driver.FileTreeHashBytes() != toDriver.FileTreeHashBytes() {
		t.Fatalf("the difference gave another tree: %+v", driver.FileTreeCopy())
	}
	return sequence.Operations
}

func TestFunctionalFileLogReOperationSequenceDifferenceCompute(t *testing.T) {
	sourceTree := fileLogTestDriver(t).FileTreeCopy()
	changedTree := sourceTree.FileLogFileTreeCopyMakeFof()
	changedTree.Entries["/"] = FileLogFileTreeNode{FileLogFileTreeNodeDirectory: true, FileLogFileTreeNodePermissionCode: 0o700}
	changedTree.Entries["/src/main.go"] = FileLogFileTreeNode{FileLogFileTreeNodePermissionCode: 0o644, FileLogFileTreeNodeBytes: []byte("package main\n\nfunc main() {\n\tprintln(2)\n}\n")}
	changedTree.Entries["/log.bin"] = FileLogFileTreeNode{FileLogFileTreeNodePermissionCode: 0o600, FileLogFileTreeNodeBytes: []byte{0, 1, 2, 30, 40, 41, 7, 8, 9}}
	changedTree.Entries["/empty.txt"] = FileLogFileTreeNode{FileLogFileTreeNodeDirectory: true, FileLogFileTreeNodePermissionCode: 0o755}
	changedTree.Entries["/empty.txt/inner.txt"] = FileLogFileTreeNode{FileLogFileTreeNodePermissionCode: 0o644, FileLogFileTreeNodeBytes: []byte("now a directory\n")}
	delete(changedTree.Entries, "/src/lib")
	delete(changedTree.Entries, "/src/lib/a.txt")
	changedTree.Entries["/src/lib"] = FileLogFileTreeNode{FileLogFileTreeNodePermissionCode: 0o644, FileLogFileTreeNodeBytes: []byte("now a file")}
	changedTree.Entries["/new"] = FileLogFileTreeNode{FileLogFileTreeNodeDirectory: true, FileLogFileTreeNodePermissionCode: 0o750}
	changedTree.Entries["/new/deep"] = FileLogFileTreeNode{FileLogFileTreeNodeDirectory: true, FileLogFileTreeNodePermissionCode: 0o755}
	changedTree.Entries["/new/deep/file"] = FileLogFileTreeNode{FileLogFileTreeNodePermissionCode: 0o640, FileLogFileTreeNodeBytes: []byte{0, 0, 1}}
	cases := []struct {
		testName string
		fromTree FileLogFileTree
		toTree   FileLogFileTree
	}{
		{"same tree", sourceTree, sourceTree},
		{"empty to tree", FileLogFileTreeEmptyCreate(), sourceTree},
		{"tree to empty", sourceTree, FileLogFileTreeEmptyCreate()},
		{"changes of every kind", sourceTree, changedTree},
		{"changes back", changedTree, sourceTree},
	}
	for _, testCase := range cases {
		t.Run(testCase.testName, func(t *testing.T) {
			operations := fileLogTestDifferenceApply(t, testCase.fromTree, testCase.toTree)
			if testCase.testName == "same tree" && len(operations) != 0 {
				t.Fatalf("equal trees gave %d operations", len(operations))
			}
		})
	}
}

// A changed text file is one line delta and a changed binary file the
// remove and insert of the bytes between the common prefix and suffix.
func TestFunctionalFileLogReOperationSequenceDifferenceComputeFileBytes(t *testing.T) {
	fromTree := FileLogFileTreeEmptyCreate()
	fromTree.Entries["/a.txt"] = FileLogFileTreeNode{FileLogFileTreeNodePermissionCode: 0o644, FileLogFileTreeNodeBytes: []byte("one\ntwo\nthree\n")}
	fromTree.Entries["/b.bin"] = FileLogFileTreeNode{FileLogFileTreeNodePermissionCode: 0o644, FileLogFileTreeNodeBytes: []byte{1, 2, 3, 4, 0, 5}}
	toTree := fromTree.FileLogFileTreeCopyMakeFof()
	toTree.Entries["/a.txt"] = FileLogFileTreeNode{FileLogFileTreeNodePermissionCode: 0o644, FileLogFileTreeNodeBytes: []byte("one\n2\nthree\n")}
	toTree.Entries["/b.bin"] = FileLogFileTreeNode{FileLogFileTreeNodePermissionCode: 0o644, FileLogFileTreeNodeBytes: []byte{1, 2, 9, 9, 9, 0, 5}}
	operations := fileLogTestDifferenceApply(t, fromTree, toTree)
	if len(operations) != 3 || operations[0].TypeCode != FileLogReOperationTypeCodeFileTextDeltaApply ||
		operations[1].TypeCode != FileLogReOperationTypeCodeFileBytesRemove || operations[1].FileBytesRemove.OffsetIndex != 2 || operations[1].FileBytesRemove.RemovedByteCount != 2 ||
		operations[2].TypeCode != FileLogReOperationTypeCodeFileBytesInsert || string(operations[2].FileBytesInsert.Bytes) != string([]byte{9, 9, 9}) {
		t.Fatalf("operations %+v", operations)
	}
}

func TestFunctionalFileLogReOperationSequenceDifferenceComputeInvalid(t *testing.T) {
	noRoot := FileLogFileTree{Entries: map[FileLogPathText]FileLogFileTreeNode{"/a": {FileLogFileTreeNodePermissionCode: 0o644}}}
	empty := FileLogFileTreeEmptyCreate()
	if _, err := FileLogReOperationSequenceDifferenceCompute(noRoot, empty); !errors.Is(err, FileLogOperationInvalidError) {
		t.Fatalf("from tree without a root: %v", err)
	}
	if _, err := FileLogReOperationSequenceDifferenceCompute(empty, noRoot); !errors.Is(err, FileLogOperationInvalidError) {
		t.Fatalf("to tree without a root: %v", err)
	}
}
