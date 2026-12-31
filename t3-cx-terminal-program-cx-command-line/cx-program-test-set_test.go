package cx

import (
	"strings"
	"testing"
)

// cxProgramTestSet is a set of bits, each a group of CX program tests.
type cxProgramTestSet uint8

const (
	cxProgramTestSetStable cxProgramTestSet = 1 << iota
	cxProgramTestSetIssue
	cxProgramTestSetGui
	cxProgramTestSetExamples
)

// cxProgramTestSetsEnv names the groups to run, joined by commas. A test of
// two groups runs only when both are named.
const cxProgramTestSetsEnv = "CX_PROGRAM_TEST_SETS"

// cxProgramTestSetsDefaultText is what runs without cxProgramTestSetsEnv.
const cxProgramTestSetsDefaultText = "stable,examples"

// cxProgramTestSetsParse returns the groups that setsText names.
func cxProgramTestSetsParse(t *testing.T, setsText string) cxProgramTestSet {
	if setsText == "" {
		setsText = cxProgramTestSetsDefaultText
	}
	var sets cxProgramTestSet
	for _, setName := range strings.Split(setsText, ",") {
		switch setName {
		case "stable":
			sets |= cxProgramTestSetStable
		case "issue":
			sets |= cxProgramTestSetIssue
		case "gui":
			sets |= cxProgramTestSetGui
		case "examples":
			sets |= cxProgramTestSetExamples
		default:
			t.Fatalf("%s names the group %q, want stable, issue, gui or examples", cxProgramTestSetsEnv, setName)
		}
	}
	return sets
}
