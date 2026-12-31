package cx

import (
	"strconv"
	"strings"
	"testing"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// A program with thousands of functions, lines and arguments compiles and prints no
// warning (docs/ObjectModel.md).
func TestFunctionalObjectModelManyObjects(t *testing.T) {
	const functionCount = 3000
	var source strings.Builder
	source.WriteString("package main\n\n")
	wantSum := 0
	for index := range functionCount {
		source.WriteString("func add" + strconv.Itoa(index) + "(x i32) (y i32) {\n\ty = x + " + strconv.Itoa(index%7) + "\n}\n\n")
		wantSum += index % 7
	}
	source.WriteString("func main() {\n\tvar s i32\n")
	for index := range functionCount {
		source.WriteString("\ts = add" + strconv.Itoa(index) + "(s)\n")
	}
	source.WriteString("\tprintf(\"%d\\n\", s)\n}\n")

	code, output, warnings := sourceRunStreams(t, "managers.cx", source.String())
	if code != int(valuetypes.CXSuccess) || output != strconv.Itoa(wantSum)+"\n" || warnings != "" {
		t.Fatalf("exit %d, output %q, stderr %q, want 0 and %d", code, output, warnings, wantSum)
	}
}
