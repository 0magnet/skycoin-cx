package gostd

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

// The report is written by hand, so this compares the functions it lists for each
// package, and their count, with the library.
func TestFunctionalBindingReportMatchesLibrary(t *testing.T) {
	report, err := os.ReadFile("binding-report.txt")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]string{}
	packageName := ""
	for line := range strings.Lines(string(report)) {
		line = strings.TrimSpace(line)
		if _, after, found := strings.Cut(line, " as sys/"); found {
			packageName, _, _ = strings.Cut(after, ":")
			got[packageName] = []string{after}
		} else if names, found := strings.CutPrefix(line, "bound: "); found {
			got[packageName] = append(got[packageName], strings.Fields(names)...)
		}
	}
	want := map[string][]string{}
	for _, function := range GoStandardLibraryMakeFof().RegisteredLibraryDefinitionFunctions {
		functionPackage, name, _ := strings.Cut(function.RegisteredFunctionDefinitionName, ".")
		if name != "ReferenceCount" && name != "ReferenceRelease" {
			want[functionPackage] = append(want[functionPackage], name)
		}
	}
	for functionPackage, names := range want {
		if len(got[functionPackage]) == 0 {
			t.Errorf("the report has no package sys/%s", functionPackage)
			continue
		}
		title, reported := got[functionPackage][0], got[functionPackage][1:]
		slices.Sort(names)
		slices.Sort(reported)
		if !slices.Equal(names, reported) {
			t.Errorf("the report of sys/%s lists\n%s\nthe library has\n%s", functionPackage, reported, names)
		}
		if !strings.HasPrefix(title, fmt.Sprintf("%s: %d bound,", functionPackage, len(names))) {
			t.Errorf("the report has the title %q, sys/%s has %d functions", title, functionPackage, len(names))
		}
	}
	if len(got) != len(want) {
		t.Errorf("the report has %d packages, the library has %d", len(got), len(want))
	}
}
