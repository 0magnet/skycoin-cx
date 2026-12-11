package filelogre

import (
	"bytes"
	"slices"
	"strings"
	"unicode/utf8"

	filelogdriver "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filelogdriver"
)

// FileLogReOperationSequenceDifferenceCompute returns the operations that
// turn fromTree into toTree, removals first, or fails when a tree fails
// EntriesCheck. A changed file is a FileTextDeltaApply when both sides are
// UTF-8 with no zero byte, else a remove and insert. Moves are not detected.
func FileLogReOperationSequenceDifferenceCompute(fromTree, toTree filelogdriver.FileLogFileTree) (FileLogReOperationSequence, error) {
	if err := fromTree.EntriesCheck(); err != nil {
		return FileLogReOperationSequence{}, err
	}
	if err := toTree.EntriesCheck(); err != nil {
		return FileLogReOperationSequence{}, err
	}
	var sequence FileLogReOperationSequence
	var removedDirectoryPrefixes []string
	for _, fromPath := range fileLogFileTreePathsSortedRead(fromTree) {
		if fromPath == filelogdriver.FileLogPathRootText {
			continue
		}
		fromEntry := fromTree.Entries[fromPath]
		toEntry, found := toTree.Entries[fromPath]
		if found && toEntry.Directory == fromEntry.Directory {
			continue
		}
		if slices.ContainsFunc(removedDirectoryPrefixes, func(prefix string) bool { return strings.HasPrefix(string(fromPath), prefix) }) {
			continue
		}
		if fromEntry.Directory {
			removedDirectoryPrefixes = append(removedDirectoryPrefixes, string(fromPath)+"/")
			sequence.Operations = append(sequence.Operations, FileLogReOperation{Kind: FileLogReOperationKindDirectoryRemove, DirectoryRemove: FileLogReOperationDirectoryRemove{PathText: fromPath}})
		} else {
			sequence.Operations = append(sequence.Operations, FileLogReOperation{Kind: FileLogReOperationKindFileRemove, FileRemove: FileLogReOperationFileRemove{PathText: fromPath}})
		}
	}
	for _, toPath := range fileLogFileTreePathsSortedRead(toTree) {
		toEntry := toTree.Entries[toPath]
		fromEntry, found := fromTree.Entries[toPath]
		if !found || fromEntry.Directory != toEntry.Directory {
			if toEntry.Directory {
				sequence.Operations = append(sequence.Operations, FileLogReOperation{Kind: FileLogReOperationKindDirectoryCreate, DirectoryCreate: FileLogReOperationDirectoryCreate{PathText: toPath, CreatedDirectory: filelogdriver.FileLogDirectorySnapshot{PermissionCode: toEntry.PermissionCode}}})
			} else {
				sequence.Operations = append(sequence.Operations, FileLogReOperation{Kind: FileLogReOperationKindFileCreate, FileCreate: FileLogReOperationFileCreate{PathText: toPath, CreatedFile: filelogdriver.FileLogFileSnapshot{Bytes: bytes.Clone(toEntry.Bytes), PermissionCode: toEntry.PermissionCode}}})
			}
			continue
		}
		if fromEntry.PermissionCode != toEntry.PermissionCode {
			sequence.Operations = append(sequence.Operations, FileLogReOperation{Kind: FileLogReOperationKindFileModeSet, FileModeSet: FileLogReOperationFileModeSet{PathText: toPath, PermissionCode: toEntry.PermissionCode}})
		}
		if toEntry.Directory || bytes.Equal(fromEntry.Bytes, toEntry.Bytes) {
			continue
		}
		textual := utf8.Valid(fromEntry.Bytes) && utf8.Valid(toEntry.Bytes) && bytes.IndexByte(fromEntry.Bytes, 0) < 0 && bytes.IndexByte(toEntry.Bytes, 0) < 0
		if textual {
			sequence.Operations = append(sequence.Operations, FileLogReOperation{Kind: FileLogReOperationKindFileTextDeltaApply, FileTextDeltaApply: FileLogReOperationFileTextDeltaApply{PathText: toPath, Hunks: FileLogTextDeltaHunksCompute(fromEntry.Bytes, toEntry.Bytes)}})
			continue
		}
		sequence.Operations = append(sequence.Operations, fileLogReOperationsBytesDifferenceCompute(toPath, fromEntry.Bytes, toEntry.Bytes)...)
	}
	return sequence, nil
}

// fileLogFileTreePathsSortedRead returns the paths of the tree in byte
// order, which puts every directory before the entries below it.
func fileLogFileTreePathsSortedRead(fileTree filelogdriver.FileLogFileTree) []filelogdriver.FileLogPathText {
	paths := make([]filelogdriver.FileLogPathText, 0, len(fileTree.Entries))
	for entryPath := range fileTree.Entries {
		paths = append(paths, entryPath)
	}
	slices.Sort(paths)
	return paths
}

// fileLogReOperationsBytesDifferenceCompute returns the remove and insert
// that replace the bytes between the common prefix and suffix.
func fileLogReOperationsBytesDifferenceCompute(filePath filelogdriver.FileLogPathText, fromBytes, toBytes []byte) []FileLogReOperation {
	prefixCount := 0
	for prefixCount < len(fromBytes) && prefixCount < len(toBytes) && fromBytes[prefixCount] == toBytes[prefixCount] {
		prefixCount++
	}
	suffixCount := 0
	for suffixCount < len(fromBytes)-prefixCount && suffixCount < len(toBytes)-prefixCount && fromBytes[len(fromBytes)-1-suffixCount] == toBytes[len(toBytes)-1-suffixCount] {
		suffixCount++
	}
	var operations []FileLogReOperation
	if removedByteCount := len(fromBytes) - prefixCount - suffixCount; removedByteCount > 0 {
		operations = append(operations, FileLogReOperation{Kind: FileLogReOperationKindFileBytesRemove, FileBytesRemove: FileLogReOperationFileBytesRemove{PathText: filePath, OffsetIndex: prefixCount, RemovedByteCount: removedByteCount}})
	}
	if insertedBytes := toBytes[prefixCount : len(toBytes)-suffixCount]; len(insertedBytes) > 0 {
		operations = append(operations, FileLogReOperation{Kind: FileLogReOperationKindFileBytesInsert, FileBytesInsert: FileLogReOperationFileBytesInsert{PathText: filePath, OffsetIndex: prefixCount, Bytes: bytes.Clone(insertedBytes)}})
	}
	return operations
}
