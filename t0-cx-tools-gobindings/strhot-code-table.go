package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	strhotCodesFileName = "scripts-check/string-operations-in-run-loop-codes.txt"
	// strhotBindingNote is the note of a handler's code in scripts-check/string-operations-in-run-loop-codes.txt
	// and the reason of its VIOLATION comment.
	strhotBindingNote = "the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md"
)

// strhotCodeTable is scripts-check/string-operations-in-run-loop-codes.txt of docs/StringsHotPath.md, which gives
// each handler of a bound function that passes a string a code. A code keeps
// its number across runs, and the code of a handler no longer written is
// marked removed, never deleted.
type strhotCodeTable struct {
	TableLines []string
	// TableLineIndexes finds the line of a code by "file function", and
	// TableCodes its number.
	TableLineIndexes map[string]int
	TableCodes       map[string]int
	TableNextCode    int
	// TableWrittenFiles are the files this run wrote, and TableUsedCodes
	// the "file function" keys of the handlers in them that have a code.
	TableWrittenFiles map[string]bool
	TableUsedCodes    map[string]bool
}

func strhotCodeTableRead(root string) (*strhotCodeTable, error) {
	codesText, err := os.ReadFile(filepath.Join(root, strhotCodesFileName))
	if err != nil {
		return nil, err
	}
	table := &strhotCodeTable{
		TableLines:        strings.Split(strings.TrimSuffix(string(codesText), "\n"), "\n"),
		TableLineIndexes:  map[string]int{},
		TableCodes:        map[string]int{},
		TableNextCode:     1,
		TableWrittenFiles: map[string]bool{},
		TableUsedCodes:    map[string]bool{},
	}
	for index, line := range table.TableLines {
		fields := strings.Fields(line)
		if len(fields) < 5 || !strings.HasPrefix(fields[0], "STRHOT-") {
			continue
		}
		code, err := strconv.Atoi(strings.TrimPrefix(fields[0], "STRHOT-"))
		if err != nil {
			return nil, fmt.Errorf("%s line %d: %w", strhotCodesFileName, index+1, err)
		}
		table.TableLineIndexes[fields[3]+" "+fields[4]] = index
		table.TableCodes[fields[3]+" "+fields[4]] = code
		if code >= table.TableNextCode {
			table.TableNextCode = code + 1
		}
	}
	return table, nil
}

// codeOf returns the code of function in file, the one it had or the next
// free number, as a boundary code.
func (table *strhotCodeTable) codeOf(file string, function string) int {
	key := file + " " + function
	table.TableUsedCodes[key] = true
	line := fmt.Sprintf("B boundary %s %s %s", file, function, strhotBindingNote)
	if index, found := table.TableLineIndexes[key]; found {
		code := table.TableCodes[key]
		table.TableLines[index] = fmt.Sprintf("STRHOT-%d %s", code, line)
		return code
	}
	code := table.TableNextCode
	table.TableNextCode++
	table.TableLineIndexes[key] = len(table.TableLines)
	table.TableCodes[key] = code
	table.TableLines = append(table.TableLines, fmt.Sprintf("STRHOT-%d %s", code, line))
	return code
}

// write marks removed the codes of the written files whose handler has
// none any more, and writes the table.
func (table *strhotCodeTable) write(root string) error {
	for key, index := range table.TableLineIndexes {
		file, _, _ := strings.Cut(key, " ")
		fields := strings.Fields(table.TableLines[index])
		if !table.TableWrittenFiles[file] || table.TableUsedCodes[key] || fields[2] == "removed" {
			continue
		}
		fields[2] = "removed"
		table.TableLines[index] = strings.Join(fields, " ")
	}
	return os.WriteFile(filepath.Join(root, strhotCodesFileName), []byte(strings.Join(table.TableLines, "\n")+"\n"), 0o644)
}
