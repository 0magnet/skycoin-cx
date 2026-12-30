package sourcechecks

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// nameAllowlistFileName lists the names that may still break the Naming rules.
const nameAllowlistFileName = "scripts-check/naming-rule-exceptions.txt"

// TestIntegrationNames checks the Go names, the commands of the host ABI, the
// CX library functions and the Docker files against docs/NamingStandard.md.
func TestIntegrationNames(t *testing.T) {
	t.Chdir(repositoryRoot)
	for _, tableFile := range []NameFilePathText{OpcodeTableFile, LibraryFunctionTableFile} {
		if _, err := os.Stat(string(tableFile)); err != nil {
			t.Error(err)
		}
	}
	var report strings.Builder
	clean, err := namesCheck(".", nameAllowlistFileName, &report)
	if err != nil {
		t.Fatal(err)
	}
	if !clean {
		t.Error("\n" + report.String())
	}
}

// namesCheck checks the names of one repository, writes the findings to
// report and reports whether there are none.
func namesCheck(repositoryPath, allowlistPath string, report *strings.Builder) (bool, error) {
	rows, err := RepositoryNames(repositoryPath)
	if err != nil {
		return false, err
	}
	NameRowsSort(rows)
	return NameCheckRun(rows, allowlistPath, report)
}

// GoFilesWalk calls visit with the slash separated relative path of every Go
// file of a repository. Hidden folders, vendor, testdata and node_modules are
// skipped.
func GoFilesWalk(absolutePath string, visit func(relativePath NameFilePathText)) error {
	return filepath.WalkDir(absolutePath, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		base := entry.Name()
		if entry.IsDir() {
			if path != absolutePath && NameDirectorySkipCheck(base) {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(base) != ".go" {
			return nil
		}
		relativePath, err := filepath.Rel(absolutePath, path)
		if err != nil {
			return err
		}
		visit(NameFilePathText(filepath.ToSlash(relativePath)))
		return nil
	})
}

// RepositoryNames returns the names that one repository declares in its Go
// files, opcode tables and Docker files.
func RepositoryNames(repositoryPath string) ([]NameRow, error) {
	absolutePath, err := filepath.Abs(repositoryPath)
	if err != nil {
		return nil, err
	}
	repository := NameRepositoryName(filepath.Base(absolutePath))
	goFiles := map[string][]NameFilePathText{}
	err = GoFilesWalk(absolutePath, func(relativePath NameFilePathText) {
		directory := path.Dir(string(relativePath))
		goFiles[directory] = append(goFiles[directory], relativePath)
	})
	if err != nil {
		return nil, err
	}
	var rows []NameRow
	for _, files := range goFiles {
		directoryRows, err := GoDirectoryNames(repository, absolutePath, files)
		if err != nil {
			return nil, err
		}
		rows = append(rows, directoryRows...)
	}
	opcodeRows, err := OpcodeNames(repository, absolutePath)
	if err != nil {
		return nil, err
	}
	rows = append(rows, opcodeRows...)
	dockerRows, err := DockerFileNamesRead(repository, absolutePath)
	if err != nil {
		return nil, err
	}
	return append(rows, dockerRows...), nil
}

// NameDirectorySkipCheck reports whether the walks leave out a folder of this name.
func NameDirectorySkipCheck(directoryBaseName string) bool {
	return strings.HasPrefix(directoryBaseName, ".") || directoryBaseName == "vendor" || directoryBaseName == "testdata" || directoryBaseName == "node_modules"
}

// NameRowsSort orders rows by repository, file, line, column, then kind and
// name so the output is stable.
func NameRowsSort(rows []NameRow) {
	sort.Slice(rows, func(leftIndex, rightIndex int) bool {
		left, right := rows[leftIndex], rows[rightIndex]
		if left.NameRowRepository != right.NameRowRepository {
			return left.NameRowRepository < right.NameRowRepository
		}
		if left.NameRowFile != right.NameRowFile {
			return left.NameRowFile < right.NameRowFile
		}
		if left.NameRowLine != right.NameRowLine {
			return left.NameRowLine < right.NameRowLine
		}
		if left.NameRowColumn != right.NameRowColumn {
			return left.NameRowColumn < right.NameRowColumn
		}
		if left.NameRowDeclarationType != right.NameRowDeclarationType {
			return left.NameRowDeclarationType < right.NameRowDeclarationType
		}
		return left.NameRowDeclaredName < right.NameRowDeclaredName
	})
}
