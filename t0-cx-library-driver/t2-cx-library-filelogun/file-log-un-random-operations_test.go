package filelogun

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	filelogdriver "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filelogdriver"
	filelogre "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-library-filelogre"
)

// fileLogTestRandomOperation returns a random operation in redo-only form,
// built from what the driver holds. It may conflict, as a real caller's can.
func fileLogTestRandomOperation(random *rand.Rand, driver *filelogdriver.FileLogFileTreeInMemory) filelogre.FileLogReOperation {
	fileTree := driver.FileTreeCopy()
	var files, directories []filelogdriver.FileLogPathText
	for entryPath, entry := range fileTree.Entries {
		if entry.FileLogFileTreeNodeDirectory {
			directories = append(directories, entryPath)
		} else {
			files = append(files, entryPath)
		}
	}
	slices.Sort(files)
	slices.Sort(directories)
	childPath := func() filelogdriver.FileLogPathText {
		parent := directories[random.IntN(len(directories))]
		return filelogdriver.FileLogPathText(fmt.Sprintf("%s/%c", strings.TrimSuffix(string(parent), "/"), 'a'+random.IntN(5)))
	}
	randomBytes := func(limit int) []byte {
		generated := make([]byte, random.IntN(limit))
		for byteIndex := range generated {
			generated[byteIndex] = byte(random.IntN(256))
		}
		return generated
	}
	randomText := func() []byte {
		var text bytes.Buffer
		for range random.IntN(8) {
			fmt.Fprintf(&text, "line %d\n", random.IntN(4))
		}
		if random.IntN(3) == 0 {
			text.WriteString("tail")
		}
		return text.Bytes()
	}
	permission := filelogdriver.FileLogPermissionCode(random.IntN(0o1000))
	if len(files) == 0 || random.IntN(6) == 0 {
		if random.IntN(3) == 0 {
			created := filelogdriver.FileLogDirectorySnapshot{PermissionCode: permission}
			if random.IntN(2) == 0 {
				created.Entries = []filelogdriver.FileLogDirectoryEntry{
					{RelativePathText: "inner", Directory: true, PermissionCode: 0o755},
					{RelativePathText: "inner/file", PermissionCode: 0o644, Bytes: randomText()},
				}
			}
			return filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeDirectoryCreate, DirectoryCreate: filelogre.FileLogReOperationDirectoryCreate{PathText: childPath(), CreatedDirectory: created}}
		}
		return filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeFileCreate, FileCreate: filelogre.FileLogReOperationFileCreate{PathText: childPath(), CreatedFile: filelogdriver.FileLogFileSnapshot{Bytes: randomText(), PermissionCode: permission}}}
	}
	file := files[random.IntN(len(files))]
	content := fileTree.Entries[file].FileLogFileTreeNodeBytes
	switch random.IntN(9) {
	case 0:
		return filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeFileMove, FileMove: filelogre.FileLogReOperationFileMove{SourcePathText: file, TargetPathText: childPath()}}
	case 1:
		return filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeFileTextDeltaApply, FileTextDeltaApply: filelogre.FileLogReOperationFileTextDeltaApply{PathText: file, Hunks: filelogre.FileLogTextDeltaHunksCompute(content, randomText())}}
	case 2:
		return filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeFileBytesAppend, FileBytesAppend: filelogre.FileLogReOperationFileBytesAppend{PathText: file, Bytes: randomBytes(16)}}
	case 3:
		return filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeFileBytesInsert, FileBytesInsert: filelogre.FileLogReOperationFileBytesInsert{PathText: file, OffsetIndex: random.IntN(len(content) + 1), Bytes: randomBytes(16)}}
	case 4:
		offset := random.IntN(len(content) + 1)
		return filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeFileBytesRemove, FileBytesRemove: filelogre.FileLogReOperationFileBytesRemove{PathText: file, OffsetIndex: offset, RemovedByteCount: random.IntN(len(content) - offset + 1)}}
	case 5:
		return filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeFileRemove, FileRemove: filelogre.FileLogReOperationFileRemove{PathText: file}}
	case 6:
		return filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeDirectoryRemove, DirectoryRemove: filelogre.FileLogReOperationDirectoryRemove{PathText: directories[random.IntN(len(directories))]}}
	case 7:
		every := append(files, directories...)
		return filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeFileModeSet, FileModeSet: filelogre.FileLogReOperationFileModeSet{PathText: every[random.IntN(len(every))], PermissionCode: permission}}
	}
	return filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeFileMove, FileMove: filelogre.FileLogReOperationFileMove{SourcePathText: file, TargetPathText: files[random.IntN(len(files))]}}
}

// TestFunctionalFileLogUnRandomOperations applies random operations in both sequences, then
// checks backward and forward play, replay, rewind and the rebuild.
func TestFunctionalFileLogUnRandomOperations(t *testing.T) {
	for seed := range uint64(40) {
		t.Run(fmt.Sprint("seed", seed), func(t *testing.T) {
			random := rand.New(rand.NewPCG(seed, 1))
			empty := filelogdriver.FileLogFileTreeEmptyCreate()
			unDriver, err := filelogdriver.FileLogFileTreeInMemoryMakeFof(empty)
			if err != nil {
				t.Fatal(err)
			}
			reDriver, err := filelogdriver.FileLogFileTreeInMemoryMakeFof(empty)
			if err != nil {
				t.Fatal(err)
			}
			var unSequence FileLogUnOperationPairSequence
			var reSequence filelogre.FileLogReOperationSequence
			hashes := [][sha256.Size]byte{unDriver.FileTreeHashBytes()}
			kinds := map[filelogre.FileLogReOperationTypeCode]bool{}
			for range 300 {
				operation := fileLogTestRandomOperation(random, unDriver)
				if err := unSequence.OperationApplyAppend(unDriver, operation); err != nil {
					continue
				}
				if err := reSequence.OperationApplyAppend(reDriver, operation); err != nil {
					t.Fatal("Re sequence refused what the Un sequence took:", err)
				}
				kinds[operation.TypeCode] = true
				hashes = append(hashes, unDriver.FileTreeHashBytes())
				if random.IntN(25) == 0 {
					reSequence.FileTreeAtOperationIndexAppend(reDriver)
				}
			}
			if len(kinds) != 10 {
				t.Fatalf("only %d of the 10 kinds were applied", len(kinds))
			}
			last := len(hashes) - 1
			t.Logf("%d operations applied, %d file trees", last, len(reSequence.FileTreesAtOperationIndex))
			if reDriver.FileTreeHashBytes() != hashes[last] {
				t.Fatal("the two logs' drivers differ")
			}
			for step := last; step > 0; step-- {
				if err := unSequence.OperationBackwardPlay(unDriver); err != nil {
					t.Fatalf("backward from %d: %v", step, err)
				}
				if unDriver.FileTreeHashBytes() != hashes[step-1] {
					t.Fatalf("backward to %d gave another state", step-1)
				}
			}
			for step := 1; step <= last; step++ {
				if err := unSequence.OperationForwardPlay(unDriver); err != nil {
					t.Fatalf("forward to %d: %v", step, err)
				}
				if unDriver.FileTreeHashBytes() != hashes[step] {
					t.Fatalf("forward to %d gave another state", step)
				}
			}
			for _, operationCount := range []int{0, last / 3, last / 2, last} {
				fromEmpty, err := reSequence.EmptyReplay(operationCount)
				if err != nil || fromEmpty.FileTreeHashBytes() != hashes[operationCount] {
					t.Fatalf("replay from empty to %d: %v", operationCount, err)
				}
				rewound, err := reSequence.OperationCountRewind(operationCount)
				if err != nil || rewound.FileTreeHashBytes() != hashes[operationCount] {
					t.Fatalf("rewind to %d: %v", operationCount, err)
				}
			}
			for treeIndex, treeAtIndex := range reSequence.FileTreesAtOperationIndex {
				fromTree, err := reSequence.FileTreeAtOperationIndexReplay(treeIndex, last)
				if err != nil || fromTree.FileTreeHashBytes() != hashes[last] {
					t.Fatalf("replay from treeAtIndex %d at %d: %v", treeIndex, treeAtIndex.OperationIndex, err)
				}
			}
			buildDriver, err := filelogdriver.FileLogFileTreeInMemoryMakeFof(empty)
			if err != nil {
				t.Fatal(err)
			}
			built, err := FileLogUnOperationPairSequenceBuild(reSequence, buildDriver)
			if err != nil {
				t.Fatal(err)
			}
			builtEncoded, err := FileLogUnOperationPairSequenceEncode(built)
			if err != nil {
				t.Fatal(err)
			}
			appendedEncoded, err := FileLogUnOperationPairSequenceEncode(unSequence)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(builtEncoded, appendedEncoded) || buildDriver.FileTreeHashBytes() != hashes[last] {
				t.Fatal("the Un sequence built from the Re sequence differs from the appended one")
			}
		})
	}
}

func TestFunctionalFileLogUnOperationPairSequencePlayConflict(t *testing.T) {
	driver := fileLogTestDriver(t)
	var unSequence FileLogUnOperationPairSequence
	if err := unSequence.OperationApplyAppend(driver, filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeFileBytesAppend, FileBytesAppend: filelogre.FileLogReOperationFileBytesAppend{PathText: "/log.bin", Bytes: []byte{1}}}); err != nil {
		t.Fatal(err)
	}
	if err := unSequence.OperationBackwardPlay(driver); err != nil {
		t.Fatal(err)
	}
	// Another writer changes the file, so the appended operation no longer fits.
	if err := filelogre.FileLogReOperationApply(driver, filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeFileBytesAppend, FileBytesAppend: filelogre.FileLogReOperationFileBytesAppend{PathText: "/log.bin", Bytes: []byte{2}}}); err != nil {
		t.Fatal(err)
	}
	before := driver.FileTreeHashBytes()
	if err := unSequence.OperationForwardPlay(driver); err == nil || driver.FileTreeHashBytes() != before || unSequence.AppliedPairCount != 0 {
		t.Fatalf("forward play on a changed file: %v", err)
	}
}
