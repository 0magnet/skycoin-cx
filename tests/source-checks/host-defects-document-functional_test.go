package sourcechecks

import (
	"slices"
	"strings"
	"testing"
)

func TestFunctionalDocumentTablesListCodes(t *testing.T) {
	codes := map[string]hostCode{
		"HOST-001": {codeClass: "T", codeStatus: "open", codeEffects: "DR", codeFile: "t0-cx-runtime-clock/clock-read.go", codeFunction: "ClockRead", codeNote: "reads the clock"},
		"HOST-002": {codeClass: "F", codeStatus: "removed", codeEffects: "-", codeFile: "t2-cx-built-in-package-files/file-open.go", codeFunction: "*", codeNote: "opens a file"},
	}
	for _, want := range []string{
		"| runtime | 1 | 1 | 0 | 0 | 0 |",
		"| built-in-package | 1 | 0 | 0 | 0 | 1 |",
		"| all | 2 | 1 | 0 | 0 | 1 |",
		"| HOST-001 | `t0-cx-runtime-clock/clock-read.go` `ClockRead` | reads the clock | equal runs, replay | open |",
		"| HOST-002 | `t2-cx-built-in-package-files/file-open.go` | opens a file | none | removed |",
	} {
		if !strings.Contains(string(documentTables(codes)), want) {
			t.Errorf("no %q in\n%s", want, documentTables(codes))
		}
	}
}

func TestFunctionalDocumentDifferencesNameTheRows(t *testing.T) {
	codes := map[string]hostCode{
		"HOST-001": {codeClass: "T", codeStatus: "open", codeEffects: "DR", codeFile: "t0-cx-runtime-clock/clock-read.go", codeFunction: "ClockRead", codeNote: "reads the clock"},
	}
	row := "| HOST-001 | `t0-cx-runtime-clock/clock-read.go` `ClockRead` | reads the clock | equal runs, replay | open |"
	tables := string(documentTables(codes))
	for _, test := range []struct {
		tables string
		want   []string
	}{
		{tables, nil},
		{strings.Replace(tables, row+"\n", "", 1), []string{"missing line, add: " + row}},
		{strings.Replace(tables, row, row+"\n| HOST-002 | old |", 1), []string{"line not of the codes, remove: | HOST-002 | old |"}},
		{strings.Replace(tables, row, row+"\n"+row, 1), []string{"the lines have another order than the codes, or one is there twice"}},
	} {
		differences, err := documentDifferencesFind("before\n"+documentTableBegin+test.tables+documentTableEnd+"after\n", codes)
		if err != nil || !slices.Equal(differences, test.want) {
			t.Errorf("differences %q, want %q, %v", differences, test.want, err)
		}
	}
	if _, err := documentDifferencesFind("no marks", codes); err == nil {
		t.Error("a page without marks is accepted")
	}
}
