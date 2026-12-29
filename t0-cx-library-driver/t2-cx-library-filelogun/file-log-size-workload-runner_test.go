package filelogun

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	filelogdriver "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filelogdriver"
	filelogre "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-library-filelogre"
)

// fileLogSizeWorkloadRunner applies operations to a driver and a Re sequence.
type fileLogSizeWorkloadRunner struct {
	t          testing.TB
	random     *rand.Rand
	driver     *filelogdriver.FileLogFileTreeInMemory
	reSequence filelogre.FileLogReOperationSequence
}

func (runner *fileLogSizeWorkloadRunner) operationApply(operation filelogre.FileLogReOperation) {
	if err := runner.reSequence.OperationApplyAppend(runner.driver, operation); err != nil {
		runner.t.Fatalf("workload operation %s: %v", operation.TypeCode, err)
	}
}

func (runner *fileLogSizeWorkloadRunner) directoryCreate(directoryPath filelogdriver.FileLogPathText) {
	runner.operationApply(filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeDirectoryCreate, DirectoryCreate: filelogre.FileLogReOperationDirectoryCreate{PathText: directoryPath, CreatedDirectory: filelogdriver.FileLogDirectorySnapshot{PermissionCode: 0o755}}})
}

func (runner *fileLogSizeWorkloadRunner) fileCreate(filePath filelogdriver.FileLogPathText, content []byte) {
	runner.operationApply(filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeFileCreate, FileCreate: filelogre.FileLogReOperationFileCreate{PathText: filePath, CreatedFile: filelogdriver.FileLogFileSnapshot{Bytes: content, PermissionCode: 0o644}}})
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

func (runner *fileLogSizeWorkloadRunner) fileSnapshotRead(filePath filelogdriver.FileLogPathText) filelogdriver.FileLogFileSnapshot {
	file, err := runner.driver.FileSnapshotRead(filePath)
	if err != nil {
		runner.t.Fatal(err)
	}
	return file
}

// sourceEdit changes one to three lines of a file, as an agent edit does.
func (runner *fileLogSizeWorkloadRunner) sourceEdit(filePath filelogdriver.FileLogPathText) {
	file := runner.fileSnapshotRead(filePath)
	lines := filelogre.FileLogTextLinesSplit(file.Bytes)
	lineIndex := runner.random.IntN(len(lines))
	var edited []filelogre.FileLogTextLineText
	edited = append(edited, lines[:lineIndex]...)
	switch runner.random.IntN(3) {
	case 0:
		edited = append(edited, filelogre.FileLogTextLineText(fmt.Sprintf("\tlog.Printf(\"step %d reached\")\n", runner.random.IntN(1000))))
		edited = append(edited, lines[lineIndex:]...)
	case 1:
		end := min(len(lines), lineIndex+1+runner.random.IntN(3))
		for changedIndex := lineIndex; changedIndex < end; changedIndex++ {
			edited = append(edited, filelogre.FileLogTextLineText(strings.Replace(string(lines[changedIndex]), "count", "limit", 1)))
		}
		edited = append(edited, lines[end:]...)
	default:
		edited = append(edited, lines[lineIndex+1:]...)
	}
	runner.operationApply(filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeFileTextDeltaApply, FileTextDeltaApply: filelogre.FileLogReOperationFileTextDeltaApply{
		PathText: filePath,
		Hunks:    filelogre.FileLogTextDeltaHunksCompute(file.Bytes, []byte(fileLogTestLinesJoin(edited))),
	}})
}

// logEntryBytes is one binary log entry: a time delta, a level and a
// templated text with a number, as a structured logger writes.
func (runner *fileLogSizeWorkloadRunner) logEntryBytes() []byte {
	templates := []string{"request served in %d us", "cache miss for key %d", "connection %d closed", "retry %d scheduled"}
	entry := []byte{byte(runner.random.IntN(200)), byte(runner.random.IntN(4))}
	return fmt.Appendf(entry, templates[runner.random.IntN(len(templates))], runner.random.IntN(100000))
}
