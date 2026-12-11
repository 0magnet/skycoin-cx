package filelogre

import (
	"errors"
	"testing"

	filelogdriver "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filelogdriver"
)

// fileLogTestDifferenceApply applies the difference of fromTree and toTree
// to fromTree, fails unless it gives toTree, and returns the operations.
func fileLogTestDifferenceApply(t *testing.T, fromTree, toTree filelogdriver.FileLogFileTree) []FileLogReOperation {
	t.Helper()
	sequence, err := FileLogReOperationSequenceDifferenceCompute(fromTree, toTree)
	if err != nil {
		t.Fatal(err)
	}
	driver, err := filelogdriver.FileLogDriverCreate(fromTree)
	if err != nil {
		t.Fatal(err)
	}
	for operationIndex, operation := range sequence.Operations {
		if err := FileLogReOperationApply(driver, operation); err != nil {
			t.Fatalf("operation %d %v: %v", operationIndex, operation.Kind, err)
		}
	}
	toDriver, err := filelogdriver.FileLogDriverCreate(toTree)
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
	changedTree := sourceTree.Copy()
	changedTree.Entries["/"] = filelogdriver.FileLogFileTreeEntry{Directory: true, PermissionCode: 0o700}
	changedTree.Entries["/src/main.go"] = filelogdriver.FileLogFileTreeEntry{PermissionCode: 0o644, Bytes: []byte("package main\n\nfunc main() {\n\tprintln(2)\n}\n")}
	changedTree.Entries["/log.bin"] = filelogdriver.FileLogFileTreeEntry{PermissionCode: 0o600, Bytes: []byte{0, 1, 2, 30, 40, 41, 7, 8, 9}}
	changedTree.Entries["/empty.txt"] = filelogdriver.FileLogFileTreeEntry{Directory: true, PermissionCode: 0o755}
	changedTree.Entries["/empty.txt/inner.txt"] = filelogdriver.FileLogFileTreeEntry{PermissionCode: 0o644, Bytes: []byte("now a directory\n")}
	delete(changedTree.Entries, "/src/lib")
	delete(changedTree.Entries, "/src/lib/a.txt")
	changedTree.Entries["/src/lib"] = filelogdriver.FileLogFileTreeEntry{PermissionCode: 0o644, Bytes: []byte("now a file")}
	changedTree.Entries["/new"] = filelogdriver.FileLogFileTreeEntry{Directory: true, PermissionCode: 0o750}
	changedTree.Entries["/new/deep"] = filelogdriver.FileLogFileTreeEntry{Directory: true, PermissionCode: 0o755}
	changedTree.Entries["/new/deep/file"] = filelogdriver.FileLogFileTreeEntry{PermissionCode: 0o640, Bytes: []byte{0, 0, 1}}
	cases := []struct {
		testName string
		fromTree filelogdriver.FileLogFileTree
		toTree   filelogdriver.FileLogFileTree
	}{
		{"same tree", sourceTree, sourceTree},
		{"empty to tree", filelogdriver.FileLogFileTreeEmptyCreate(), sourceTree},
		{"tree to empty", sourceTree, filelogdriver.FileLogFileTreeEmptyCreate()},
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
	fromTree := filelogdriver.FileLogFileTreeEmptyCreate()
	fromTree.Entries["/a.txt"] = filelogdriver.FileLogFileTreeEntry{PermissionCode: 0o644, Bytes: []byte("one\ntwo\nthree\n")}
	fromTree.Entries["/b.bin"] = filelogdriver.FileLogFileTreeEntry{PermissionCode: 0o644, Bytes: []byte{1, 2, 3, 4, 0, 5}}
	toTree := fromTree.Copy()
	toTree.Entries["/a.txt"] = filelogdriver.FileLogFileTreeEntry{PermissionCode: 0o644, Bytes: []byte("one\n2\nthree\n")}
	toTree.Entries["/b.bin"] = filelogdriver.FileLogFileTreeEntry{PermissionCode: 0o644, Bytes: []byte{1, 2, 9, 9, 9, 0, 5}}
	operations := fileLogTestDifferenceApply(t, fromTree, toTree)
	if len(operations) != 3 || operations[0].Kind != FileLogReOperationKindFileTextDeltaApply ||
		operations[1].Kind != FileLogReOperationKindFileBytesRemove || operations[1].FileBytesRemove.OffsetIndex != 2 || operations[1].FileBytesRemove.RemovedByteCount != 2 ||
		operations[2].Kind != FileLogReOperationKindFileBytesInsert || string(operations[2].FileBytesInsert.Bytes) != string([]byte{9, 9, 9}) {
		t.Fatalf("operations %+v", operations)
	}
}

func TestFunctionalFileLogReOperationSequenceDifferenceComputeInvalid(t *testing.T) {
	noRoot := filelogdriver.FileLogFileTree{Entries: map[filelogdriver.FileLogPathText]filelogdriver.FileLogFileTreeEntry{"/a": {PermissionCode: 0o644}}}
	empty := filelogdriver.FileLogFileTreeEmptyCreate()
	if _, err := FileLogReOperationSequenceDifferenceCompute(noRoot, empty); !errors.Is(err, filelogdriver.FileLogOperationInvalidError) {
		t.Fatalf("from tree without a root: %v", err)
	}
	if _, err := FileLogReOperationSequenceDifferenceCompute(empty, noRoot); !errors.Is(err, filelogdriver.FileLogOperationInvalidError) {
		t.Fatalf("to tree without a root: %v", err)
	}
}
