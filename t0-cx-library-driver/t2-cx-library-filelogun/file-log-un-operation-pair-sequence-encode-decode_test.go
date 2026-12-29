package filelogun

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	filelogdriver "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filelogdriver"
	filelogre "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-library-filelogre"
)

func TestFunctionalFileLogUnOperationPairSequenceEncodeDecodeRoundTrip(t *testing.T) {
	driver := fileLogTestDriver(t)
	start := driver.FileTreeCopy()
	var reSequence filelogre.FileLogReOperationSequence
	operations := []filelogre.FileLogReOperation{
		{TypeCode: filelogre.FileLogReOperationTypeCodeFileBytesRemove, FileBytesRemove: filelogre.FileLogReOperationFileBytesRemove{PathText: "/log.bin", OffsetIndex: 1, RemovedByteCount: 3}},
		{TypeCode: filelogre.FileLogReOperationTypeCodeFileMove, FileMove: filelogre.FileLogReOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib/a.txt"}},
		{TypeCode: filelogre.FileLogReOperationTypeCodeFileModeSet, FileModeSet: filelogre.FileLogReOperationFileModeSet{PathText: "/empty.txt", PermissionCode: 0o644}},
		{TypeCode: filelogre.FileLogReOperationTypeCodeDirectoryRemove, DirectoryRemove: filelogre.FileLogReOperationDirectoryRemove{PathText: "/src"}},
	}
	for _, operation := range operations {
		if err := reSequence.OperationApplyAppend(driver, operation); err != nil {
			t.Fatal(err)
		}
	}
	reSequence.FileTreeAtOperationIndexAppend(driver)
	encoded, err := filelogre.FileLogReOperationSequenceEncode(reSequence)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(encoded), `"kind":"FileBytesRemove"`) || !strings.Contains(string(encoded), `"removed_byte_count":3`) {
		t.Fatalf("unexpected keys in %s", encoded)
	}
	decoded, err := filelogre.FileLogReOperationSequenceDecode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	again, err := filelogre.FileLogReOperationSequenceEncode(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(encoded, again) {
		t.Fatalf("redo-only round trip changed the sequence:\n%s\n%s", encoded, again)
	}

	startDriver, err := filelogdriver.FileLogFileTreeInMemoryMakeFof(start)
	if err != nil {
		t.Fatal(err)
	}
	unSequence, err := FileLogUnOperationPairSequenceBuild(decoded, startDriver)
	if err != nil {
		t.Fatal(err)
	}
	unEncoded, err := FileLogUnOperationPairSequenceEncode(unSequence)
	if err != nil {
		t.Fatal(err)
	}
	unDecoded, err := FileLogUnOperationPairSequenceDecode(unEncoded)
	if err != nil {
		t.Fatal(err)
	}
	unAgain, err := FileLogUnOperationPairSequenceEncode(unDecoded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(unEncoded, unAgain) {
		t.Fatal("redo/undo round trip changed the sequence")
	}
	for range operations {
		if err := unDecoded.OperationBackwardPlay(startDriver); err != nil {
			t.Fatal(err)
		}
	}
	if startDriver.FileTreeHashBytes() != fileLogTestDriver(t).FileTreeHashBytes() {
		t.Fatal("the decoded Un sequence did not play back to the start")
	}
}

func TestFunctionalFileLogUnOperationPairSequenceDecodeInvalid(t *testing.T) {
	if _, err := FileLogUnOperationPairSequenceDecode([]byte(`{"pairs":[{"redo":{"kind":"FileExplode"}}]}`)); !errors.Is(err, filelogdriver.FileLogOperationInvalidError) {
		t.Errorf("unknown kind: %v", err)
	}
	if _, err := FileLogUnOperationPairSequenceDecode([]byte(`{"applied_pair_count":1}`)); !errors.Is(err, filelogdriver.FileLogOperationInvalidError) {
		t.Errorf("applied count past the end: %v", err)
	}
}
