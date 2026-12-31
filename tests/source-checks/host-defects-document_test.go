package sourcechecks

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

// The page with the tables of the codes and the marks around them.
const (
	documentFile       = "docs/HostDefects.md"
	documentTableBegin = "<!-- tables of scripts-check/host-use-codes.txt, checked by make check-hostdefects -->\n"
	documentTableEnd   = "<!-- end of the tables -->\n"
)

// documentClasses are the classes of scripts-check/host-use-codes.txt in the order of the page,
// each as its letter and its heading.
var documentClasses = [][2]string{
	{"H", "State"},
	{"F", "Files"},
	{"T", "Clock"},
	{"R", "Random numbers"},
	{"N", "Network"},
	{"S", "Terminal, input and output"},
	{"P", "Processes and the end of a run"},
	{"G", "Graphics and sound"},
	{"E", "Environment"},
	{"M", "Float functions"},
	{"C", "Goroutines"},
	{"D", "Order of a table"},
}

// documentLayers are the parts of CX that the check reads.
var documentLayers = []string{"compiler", "runtime", "operating-system-access", "built-in-package"}

// documentStatusTexts says what each status of scripts-check/host-use-codes.txt means on the page.
var documentStatusTexts = map[string]string{"open": "open", "host": "open, only has to move", "accepted": "stays", "removed": "removed"}

// documentEffectTexts names what each effect letter breaks.
var documentEffectTexts = [][2]string{{"D", "equal runs"}, {"R", "replay"}, {"S", "limits"}}

// TestIntegrationHostDefectsDocument checks that the tables of docs/HostDefects.md
// agree with the HOST codes, and prints the rows to add and to remove.
func TestIntegrationHostDefectsDocument(t *testing.T) {
	t.Chdir(repositoryRoot)
	codes, err := codesRead(hostUseCodesFileName)
	if err != nil {
		t.Fatal(err)
	}
	document, err := os.ReadFile(documentFile)
	if err != nil {
		t.Fatal(err)
	}
	differences, err := documentDifferencesFind(string(document), codes)
	if err != nil {
		t.Fatal(err)
	}
	for _, difference := range differences {
		t.Errorf("%s: %s", documentFile, difference)
	}
}

// documentDifferencesFind compares the lines between the marks of document
// with the tables of codes.
func documentDifferencesFind(document string, codes map[string]hostCode) ([]string, error) {
	_, rest, begun := strings.Cut(document, documentTableBegin)
	tables, _, ended := strings.Cut(rest, documentTableEnd)
	if !begun || !ended {
		return nil, errors.New("no marks around the tables")
	}
	wantTables := string(documentTables(codes))
	if tables == wantTables {
		return nil, nil
	}
	lines, wantLines := strings.Split(tables, "\n"), strings.Split(wantTables, "\n")
	var differences []string
	for _, wantLine := range wantLines {
		if !slices.Contains(lines, wantLine) {
			differences = append(differences, "missing line, add: "+wantLine)
		}
	}
	for _, line := range lines {
		if !slices.Contains(wantLines, line) {
			differences = append(differences, "line not of the codes, remove: "+line)
		}
	}
	if len(differences) == 0 {
		differences = []string{"the lines have another order than the codes, or one is there twice"}
	}
	return differences, nil
}

// documentTables returns the counts per layer and the codes of each class.
func documentTables(codes map[string]hostCode) []byte {
	var b bytes.Buffer
	b.WriteString("\n## The state of the work\n\nA layer is a part of CX, a system in the folder names. \"Only has to move\" is code that is right and sits in\nthe wrong part.\n\n| layer | places | open | only has to move | stays | removed |\n|---|---|---|---|---|---|\n")
	for _, layer := range append(slices.Clone(documentLayers), "all") {
		counts, total := map[string]int{}, 0
		for _, code := range codes {
			if layer == "all" || documentLayer(code.codeFile) == layer {
				counts[code.codeStatus]++
				total++
			}
		}
		fmt.Fprintf(&b, "| %s | %d | %d | %d | %d | %d |\n", layer, total, counts["open"], counts["host"], counts["accepted"], counts["removed"])
	}
	b.WriteString("\n## All places\n\nThe text of a removed place says what was wrong before.\n")
	for _, class := range documentClasses {
		fmt.Fprintf(&b, "\n### Places: %s\n\n| code | file and function | what it does | breaks | status |\n|---|---|---|---|---|\n", class[1])
		for _, codeName := range slices.Sorted(maps.Keys(codes)) {
			code := codes[codeName]
			if code.codeClass != class[0] {
				continue
			}
			place := "`" + code.codeFile + "`"
			if code.codeFunction != "*" {
				place += " `" + code.codeFunction + "`"
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n", codeName, place, strings.ReplaceAll(code.codeNote, "|", "\\|"), documentEffects(code.codeEffects), documentStatusTexts[code.codeStatus])
		}
	}
	b.WriteString("\n")
	return b.Bytes()
}

// documentLayer returns the layer a file of scripts-check/host-use-codes.txt belongs to.
func documentLayer(path string) string {
	if match := folderPattern.FindStringSubmatch(path); match != nil {
		return match[2]
	}
	return ""
}

// documentEffects names what the effect letters break.
func documentEffects(effects string) string {
	var texts []string
	for _, effect := range documentEffectTexts {
		if strings.Contains(effects, effect[0]) {
			texts = append(texts, effect[1])
		}
	}
	if len(texts) == 0 {
		return "none"
	}
	return strings.Join(texts, ", ")
}
