package filelog

import (
	"fmt"
)

// fileLogSizeWorkload builds a Re sequence from the empty root.
type fileLogSizeWorkload struct {
	workloadName string
	build        func(runner *fileLogSizeWorkloadRunner)
}

var fileLogSizeWorkloads = []fileLogSizeWorkload{
	{"agent-session-text-edits", func(runner *fileLogSizeWorkloadRunner) {
		runner.directoryCreate("/repo")
		var files []FileLogPathText
		for fileIndex := range 12 {
			filePath := FileLogPathText(fmt.Sprintf("/repo/file%d.go", fileIndex))
			runner.fileCreate(filePath, runner.sourceText(120))
			files = append(files, filePath)
		}
		for range 600 {
			runner.sourceEdit(files[runner.random.IntN(len(files))])
		}
	}},
	{"binary-log-appends", func(runner *fileLogSizeWorkloadRunner) {
		runner.directoryCreate("/var")
		runner.fileCreate("/var/app.log", nil)
		for range 2000 {
			runner.operationApply(FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileBytesAppend, FileBytesAppend: FileLogReOperationFileBytesAppend{PathText: "/var/app.log", Bytes: runner.logEntryBytes()}})
		}
	}},
	{"remove-heavy", func(runner *fileLogSizeWorkloadRunner) {
		runner.directoryCreate("/data")
		var files []FileLogPathText
		for directoryIndex := range 3 {
			directoryPath := FileLogPathText(fmt.Sprintf("/data/part%d", directoryIndex))
			runner.directoryCreate(directoryPath)
			for fileIndex := range 20 {
				filePath := directoryPath + FileLogPathText(fmt.Sprintf("/file%d.txt", fileIndex))
				runner.fileCreate(filePath, runner.sourceText(100))
				files = append(files, filePath)
			}
		}
		for range 200 {
			filePath := files[runner.random.IntN(len(files))]
			file := runner.fileSnapshotRead(filePath)
			removedCount := min(len(file.Bytes), 64+runner.random.IntN(448))
			runner.operationApply(FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileBytesRemove, FileBytesRemove: FileLogReOperationFileBytesRemove{PathText: filePath, OffsetIndex: runner.random.IntN(len(file.Bytes) - removedCount + 1), RemovedByteCount: removedCount}})
		}
		for _, fileIndex := range runner.random.Perm(20)[:15] {
			runner.operationApply(FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileRemove, FileRemove: FileLogReOperationFileRemove{PathText: files[fileIndex]}})
		}
		runner.operationApply(FileLogReOperation{TypeCode: FileLogReOperationTypeCodeDirectoryRemove, DirectoryRemove: FileLogReOperationDirectoryRemove{PathText: "/data/part1"}})
		runner.operationApply(FileLogReOperation{TypeCode: FileLogReOperationTypeCodeDirectoryRemove, DirectoryRemove: FileLogReOperationDirectoryRemove{PathText: "/data"}})
	}},
	{"mixed", func(runner *fileLogSizeWorkloadRunner) {
		runner.directoryCreate("/work")
		runner.fileCreate("/work/app.log", nil)
		files := []FileLogPathText{}
		for fileIndex := range 6 {
			filePath := FileLogPathText(fmt.Sprintf("/work/file%d.go", fileIndex))
			runner.fileCreate(filePath, runner.sourceText(80))
			files = append(files, filePath)
		}
		created := len(files)
		for range 800 {
			fileIndex := runner.random.IntN(len(files))
			filePath := files[fileIndex]
			file := runner.fileSnapshotRead(filePath)
			switch choice := runner.random.IntN(20); {
			case choice < 8:
				runner.sourceEdit(filePath)
			case choice < 12:
				runner.operationApply(FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileBytesAppend, FileBytesAppend: FileLogReOperationFileBytesAppend{PathText: "/work/app.log", Bytes: runner.logEntryBytes()}})
			case choice < 14:
				runner.operationApply(FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileBytesInsert, FileBytesInsert: FileLogReOperationFileBytesInsert{PathText: filePath, OffsetIndex: runner.random.IntN(len(file.Bytes) + 1), Bytes: []byte("// inserted note\n")}})
			case choice < 16:
				removedCount := min(len(file.Bytes), 1+runner.random.IntN(40))
				runner.operationApply(FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileBytesRemove, FileBytesRemove: FileLogReOperationFileBytesRemove{PathText: filePath, OffsetIndex: runner.random.IntN(len(file.Bytes) - removedCount + 1), RemovedByteCount: removedCount}})
			case choice == 16:
				target := FileLogPathText(fmt.Sprintf("/work/moved%d.go", created))
				created++
				runner.operationApply(FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileMove, FileMove: FileLogReOperationFileMove{SourcePathText: filePath, TargetPathText: target}})
				files[fileIndex] = target
			case choice == 17:
				runner.operationApply(FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileModeSet, FileModeSet: FileLogReOperationFileModeSet{PathText: filePath, PermissionCode: FileLogPermissionCode(0o600 + runner.random.IntN(2)*0o155)}})
			case choice == 18 && len(files) > 3:
				runner.operationApply(FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileRemove, FileRemove: FileLogReOperationFileRemove{PathText: filePath}})
				files = append(files[:fileIndex], files[fileIndex+1:]...)
			default:
				newPath := FileLogPathText(fmt.Sprintf("/work/new%d.go", created))
				created++
				runner.fileCreate(newPath, runner.sourceText(40))
				files = append(files, newPath)
			}
		}
	}},
}
