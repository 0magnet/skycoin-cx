package filelog

import (
	"errors"
	"testing"
)

func TestFunctionalFileLogUnOperationInverseRestores(t *testing.T) {
	mainBefore := []byte("package main\n\nfunc main() {\n\tprintln(1)\n}\n")
	mainAfter := []byte("package main\n\nimport \"os\"\n\nfunc main() {\n\tos.Exit(2)\n}\n")
	cases := []struct {
		testName  string
		operation FileLogReOperation
	}{
		{"FileCreate", FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileCreate, FileCreate: FileLogReOperationFileCreate{PathText: "/src/new.txt", CreatedFile: FileLogFileSnapshot{Bytes: []byte("new\n"), PermissionCode: 0o640}}}},
		{"FileMove", FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileMove, FileMove: FileLogReOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib/main.go"}}},
		{"FileMoveOverwrite", FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileMove, FileMove: FileLogReOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib/a.txt"}}},
		{"FileTextDeltaApply", FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileTextDeltaApply, FileTextDeltaApply: FileLogReOperationFileTextDeltaApply{PathText: "/src/main.go", Hunks: FileLogTextDeltaHunksCompute(mainBefore, mainAfter)}}},
		{"FileTextDeltaApplyEmptyFile", FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileTextDeltaApply, FileTextDeltaApply: FileLogReOperationFileTextDeltaApply{PathText: "/empty.txt", Hunks: FileLogTextDeltaHunksCompute(nil, []byte("one\ntwo"))}}},
		{"FileBytesAppend", FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileBytesAppend, FileBytesAppend: FileLogReOperationFileBytesAppend{PathText: "/log.bin", Bytes: []byte{0xff, 0xfe}}}},
		{"FileBytesInsert", FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileBytesInsert, FileBytesInsert: FileLogReOperationFileBytesInsert{PathText: "/log.bin", OffsetIndex: 4, Bytes: []byte{0xaa, 0xbb, 0xcc}}}},
		{"FileBytesInsertEnd", FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileBytesInsert, FileBytesInsert: FileLogReOperationFileBytesInsert{PathText: "/log.bin", OffsetIndex: 10, Bytes: []byte{0xaa}}}},
		{"FileBytesRemove", FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileBytesRemove, FileBytesRemove: FileLogReOperationFileBytesRemove{PathText: "/log.bin", OffsetIndex: 2, RemovedByteCount: 5}}},
		{"FileRemove", FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileRemove, FileRemove: FileLogReOperationFileRemove{PathText: "/src/main.go"}}},
		{"FileRemoveEmpty", FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileRemove, FileRemove: FileLogReOperationFileRemove{PathText: "/empty.txt"}}},
		{"DirectoryCreate", FileLogReOperation{TypeCode: FileLogReOperationTypeCodeDirectoryCreate, DirectoryCreate: FileLogReOperationDirectoryCreate{PathText: "/docs", CreatedDirectory: FileLogDirectorySnapshot{PermissionCode: 0o750}}}},
		{"DirectoryCreateTree", FileLogReOperation{TypeCode: FileLogReOperationTypeCodeDirectoryCreate, DirectoryCreate: FileLogReOperationDirectoryCreate{PathText: "/src/lib/deep", CreatedDirectory: FileLogDirectorySnapshot{PermissionCode: 0o755, Entries: []FileLogDirectoryEntry{
			{RelativePathText: "x", Directory: true, PermissionCode: 0o755},
			{RelativePathText: "x/y.txt", PermissionCode: 0o600, Bytes: []byte("y")},
		}}}}},
		{"DirectoryRemove", FileLogReOperation{TypeCode: FileLogReOperationTypeCodeDirectoryRemove, DirectoryRemove: FileLogReOperationDirectoryRemove{PathText: "/src"}}},
		{"FileModeSet", FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileModeSet, FileModeSet: FileLogReOperationFileModeSet{PathText: "/src/main.go", PermissionCode: 0o755}}},
		{"FileModeSetRoot", FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileModeSet, FileModeSet: FileLogReOperationFileModeSet{PathText: "/", PermissionCode: 0o700}}},
	}
	for _, testCase := range cases {
		t.Run(testCase.testName, func(t *testing.T) {
			driver := fileLogTestDriver(t)
			before := driver.FileTreeHashBytes()
			pair, err := FileLogUnOperationPairCapture(driver, testCase.operation)
			if err != nil {
				t.Fatal(err)
			}
			if driver.FileTreeHashBytes() != before {
				t.Fatal("the capture changed the driver")
			}
			if _, err := FileLogUnOperationApply(driver, pair.Redo); err != nil {
				t.Fatal("captured operation:", err)
			}
			after := driver.FileTreeHashBytes()
			if after == before {
				t.Fatal("the operation changed nothing")
			}
			undoPair, err := FileLogUnOperationApply(driver, pair.Undo)
			if err != nil {
				t.Fatal("inverse:", err)
			}
			if driver.FileTreeHashBytes() != before {
				t.Fatal("the inverse did not restore the prior state")
			}
			if testCase.operation.TypeCode != FileLogReOperationTypeCodeFileBytesAppend && !fileLogUnOperationsEqual(undoPair.Undo, pair.Redo) {
				t.Fatal("the inverse of the inverse is not the captured operation")
			}
			if _, err := FileLogUnOperationApply(driver, undoPair.Undo); err != nil {
				t.Fatal("inverse of the inverse:", err)
			}
			if driver.FileTreeHashBytes() != after {
				t.Fatal("the inverse of the inverse did not restore the later state")
			}
			if _, err := FileLogUnOperationApply(driver, pair.Undo); err != nil {
				t.Fatal("inverse again:", err)
			}
			if _, err := FileLogUnOperationApply(driver, pair.Redo); err != nil {
				t.Fatal("redo:", err)
			}
			if driver.FileTreeHashBytes() != after {
				t.Fatal("applying the captured operation again did not give the same state")
			}
		})
	}
}

func TestFunctionalFileLogUnOperationApplyMoveOverwriteGiven(t *testing.T) {
	driver := fileLogTestDriver(t)
	overwritten := FileLogFileSnapshot{Bytes: []byte("alpha\nbeta\n"), PermissionCode: 0o644}
	move := FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeFileMove, FileMove: FileLogUnOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib/a.txt", TargetOverwrittenFile: &overwritten}}
	before := driver.FileTreeHashBytes()
	pair, err := FileLogUnOperationApply(driver, move)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := FileLogUnOperationApply(driver, pair.Undo); err != nil || driver.FileTreeHashBytes() != before {
		t.Fatalf("the undo of a move with its overwritten file given: %v", err)
	}
}

func TestFunctionalFileLogUnOperationApplyConflictChangesNothing(t *testing.T) {
	wrongFile := FileLogFileSnapshot{Bytes: []byte("other"), PermissionCode: 0o644}
	cases := []struct {
		testName  string
		operation FileLogUnOperation
	}{
		{"FileCreateExists", FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeFileCreate, FileCreate: FileLogUnOperationFileCreate{PathText: "/src/main.go"}}},
		{"FileMoveWrongOverwritten", FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeFileMove, FileMove: FileLogUnOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib/a.txt", TargetOverwrittenFile: &wrongFile}}},
		{"FileMoveOverwrittenMissing", FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeFileMove, FileMove: FileLogUnOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib/b.txt", TargetOverwrittenFile: &wrongFile}}},
		{"FileMoveOntoDirectory", FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeFileMove, FileMove: FileLogUnOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib"}}},
		{"FileBytesRemoveWrongBytes", FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeFileBytesRemove, FileBytesRemove: FileLogUnOperationFileBytesRemove{PathText: "/log.bin", OffsetIndex: 0, RemovedBytes: []byte{9, 9}}}},
		{"FileBytesRemovePastEnd", FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeFileBytesRemove, FileBytesRemove: FileLogUnOperationFileBytesRemove{PathText: "/log.bin", OffsetIndex: 8, RemovedBytes: []byte{8, 9, 0, 0, 0}}}},
		{"FileRemoveWrongFile", FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeFileRemove, FileRemove: FileLogUnOperationFileRemove{PathText: "/src/main.go", RemovedFile: wrongFile}}},
		{"DirectoryRemoveWrongTree", FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeDirectoryRemove, DirectoryRemove: FileLogUnOperationDirectoryRemove{PathText: "/src/lib", RemovedDirectory: FileLogDirectorySnapshot{PermissionCode: 0o700}}}},
		{"FileModeSetWrongPrevious", FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeFileModeSet, FileModeSet: FileLogUnOperationFileModeSet{PathText: "/src/main.go", PermissionCode: 0o700, PreviousPermissionCode: 0o600}}},
	}
	for _, testCase := range cases {
		t.Run(testCase.testName, func(t *testing.T) {
			driver := fileLogTestDriver(t)
			before := driver.FileTreeHashBytes()
			if _, err := FileLogUnOperationApply(driver, testCase.operation); !errors.Is(err, FileLogOperationConflictError) {
				t.Fatalf("want a conflict, got %v", err)
			}
			if driver.FileTreeHashBytes() != before {
				t.Fatal("a conflicting operation changed the driver")
			}
		})
	}
}

func TestFunctionalFileLogUnOperationPairSequenceAppendInvalid(t *testing.T) {
	cases := []FileLogReOperation{
		{},
		{TypeCode: FileLogReOperationTypeCodeFileCreate, FileCreate: FileLogReOperationFileCreate{PathText: "relative.txt"}},
		{TypeCode: FileLogReOperationTypeCodeFileCreate, FileCreate: FileLogReOperationFileCreate{PathText: "/src/../x"}},
		{TypeCode: FileLogReOperationTypeCodeFileModeSet, FileModeSet: FileLogReOperationFileModeSet{PathText: "/log.bin", PermissionCode: 0o10000}},
		{TypeCode: FileLogReOperationTypeCodeDirectoryRemove, DirectoryRemove: FileLogReOperationDirectoryRemove{PathText: "/"}},
		{TypeCode: FileLogReOperationTypeCodeDirectoryCreate, DirectoryCreate: FileLogReOperationDirectoryCreate{PathText: "/d", CreatedDirectory: FileLogDirectorySnapshot{Entries: []FileLogDirectoryEntry{{RelativePathText: "a/b"}}}}},
		{TypeCode: FileLogReOperationTypeCodeFileBytesInsert, FileBytesInsert: FileLogReOperationFileBytesInsert{PathText: "/log.bin", OffsetIndex: -1}},
	}
	for caseIndex, operation := range cases {
		driver := fileLogTestDriver(t)
		var unSequence FileLogUnOperationPairSequence
		if err := unSequence.OperationApplyAppend(driver, operation); !errors.Is(err, FileLogOperationInvalidError) || len(unSequence.Pairs) != 0 {
			t.Errorf("case %d: want invalid, got %v", caseIndex, err)
		}
	}
}
