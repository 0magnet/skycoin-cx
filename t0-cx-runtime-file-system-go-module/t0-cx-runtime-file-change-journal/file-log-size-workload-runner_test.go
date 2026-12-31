package filelog

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
)

// fileLogSizeWorkloadRunner applies operations to a driver and a Re sequence.
type fileLogSizeWorkloadRunner struct {
	t          testing.TB
	random     *rand.Rand
	driver     *FileLogFileTreeInMemory
	reSequence FileLogReOperationSequence
}

func (runner *fileLogSizeWorkloadRunner) operationApply(operation FileLogReOperation) {
	if err := runner.reSequence.OperationApplyAppend(runner.driver, operation); err != nil {
		runner.t.Fatalf("workload operation %s: %v", operation.TypeCode, err)
	}
}

func (runner *fileLogSizeWorkloadRunner) directoryCreate(directoryPath FileLogPathText) {
	runner.operationApply(FileLogReOperation{TypeCode: FileLogReOperationTypeCodeDirectoryCreate, DirectoryCreate: FileLogReOperationDirectoryCreate{PathText: directoryPath, CreatedDirectory: FileLogDirectorySnapshot{PermissionCode: 0o755}}})
}

func (runner *fileLogSizeWorkloadRunner) fileCreate(filePath FileLogPathText, content []byte) {
	runner.operationApply(FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileCreate, FileCreate: FileLogReOperationFileCreate{PathText: filePath, CreatedFile: FileLogFileSnapshot{Bytes: content, PermissionCode: 0o644}}})
}

// sourceText is a Go-like source file of lineCount lines.
func (runner *fileLogSizeWorkloadRunner) sourceText(lineCount int) []byte {
	var text strings.Builder
	text.WriteString("package workload\n\n")
	for lineIndex := range lineCount {
		switch runner.random.IntN(6) {
		case 0:
			fmt.Fprintf(&text, "func step%d(count int) int {\n", lineIndex)
		case 1:
			text.WriteString("}\n")
		case 2:
			fmt.Fprintf(&text, "\t// step %d keeps the running total below %d\n", lineIndex, runner.random.IntN(1000))
		default:
			fmt.Fprintf(&text, "\ttotal%d := count*%d + %d\n", runner.random.IntN(50), runner.random.IntN(100), runner.random.IntN(1000))
		}
	}
	return []byte(text.String())
}

func (runner *fileLogSizeWorkloadRunner) fileSnapshotRead(filePath FileLogPathText) FileLogFileSnapshot {
	file, err := runner.driver.FileSnapshotRead(filePath)
	if err != nil {
		runner.t.Fatal(err)
	}
	return file
}

// sourceEdit changes one to three lines of a file, as an agent edit does.
func (runner *fileLogSizeWorkloadRunner) sourceEdit(filePath FileLogPathText) {
	file := runner.fileSnapshotRead(filePath)
	lines := FileLogTextLinesSplit(file.Bytes)
	lineIndex := runner.random.IntN(len(lines))
	var edited []FileLogTextLineText
	edited = append(edited, lines[:lineIndex]...)
	switch runner.random.IntN(3) {
	case 0:
		edited = append(edited, FileLogTextLineText(fmt.Sprintf("\tlog.Printf(\"step %d reached\")\n", runner.random.IntN(1000))))
		edited = append(edited, lines[lineIndex:]...)
	case 1:
		end := min(len(lines), lineIndex+1+runner.random.IntN(3))
		for changedIndex := lineIndex; changedIndex < end; changedIndex++ {
			edited = append(edited, FileLogTextLineText(strings.Replace(string(lines[changedIndex]), "count", "limit", 1)))
		}
		edited = append(edited, lines[end:]...)
	default:
		edited = append(edited, lines[lineIndex+1:]...)
	}
	runner.operationApply(FileLogReOperation{TypeCode: FileLogReOperationTypeCodeFileTextDeltaApply, FileTextDeltaApply: FileLogReOperationFileTextDeltaApply{
		PathText: filePath,
		Hunks:    FileLogTextDeltaHunksCompute(file.Bytes, []byte(fileLogTestLinesJoin(edited))),
	}})
}

// logEntryBytes is one binary log entry: a time delta, a level and a
// templated text with a number, as a structured logger writes.
func (runner *fileLogSizeWorkloadRunner) logEntryBytes() []byte {
	templates := []string{"request served in %d us", "cache miss for key %d", "connection %d closed", "retry %d scheduled"}
	entry := []byte{byte(runner.random.IntN(200)), byte(runner.random.IntN(4))}
	return fmt.Appendf(entry, templates[runner.random.IntN(len(templates))], runner.random.IntN(100000))
}
