package cx

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Each function of the bound Go standard library gives in CX what it gives
// in Go: testdata/<package>.cx calls each with sample inputs, and
// testdata/<package>.txt is what Go prints for the same calls, both written
// by t0-cx-tools-gobindings.
func TestFunctionalGoStandardLibrary(t *testing.T) {
	programs, err := filepath.Glob("../t5-cx-library-gostd/testdata/*.cx")
	if err != nil || len(programs) == 0 {
		t.Fatalf("no programs: %v", err)
	}
	for _, program := range programs {
		want, err := os.ReadFile(strings.TrimSuffix(program, ".cx") + ".txt")
		if err != nil {
			t.Fatal(err)
		}
		for _, executor := range []string{"old", "auto"} {
			code, output := extensionTestRun(t, mustRead(t, program), "--executor="+executor)
			if code != 0 || output != string(want) {
				t.Errorf("%s on %s: exit %d, first difference: %s", filepath.Base(program), executor, code, firstDifference(output, string(want)))
			}
		}
	}
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

// firstDifference shows the first line where got and want differ.
func firstDifference(got string, want string) string {
	gotLines, wantLines := strings.Split(got, "\n"), strings.Split(want, "\n")
	for index := 0; index < len(gotLines) || index < len(wantLines); index++ {
		var gotLine, wantLine string
		if index < len(gotLines) {
			gotLine = gotLines[index]
		}
		if index < len(wantLines) {
			wantLine = wantLines[index]
		}
		if gotLine != wantLine {
			context := ""
			for back := index; back >= 0 && back > index-6; back-- {
				if back < len(wantLines) && wantLines[back] != "" && !strings.ContainsAny(wantLines[back][:1], "-0123456789") {
					context = wantLines[back]
					break
				}
			}
			return "line " + strconv.Itoa(index+1) + " near " + context + ": got " + strconv.Quote(gotLine) + ", want " + strconv.Quote(wantLine)
		}
	}
	return "none"
}
