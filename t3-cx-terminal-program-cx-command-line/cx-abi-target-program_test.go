package cx

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
)

// hostAbiTargetProgram is one program of TestIntegrationHostAbiTargets. Its
// output does not depend on the clock or the random numbers of a run.
type hostAbiTargetProgram struct {
	hostAbiTargetProgramName      string
	hostAbiTargetProgramPath      string
	hostAbiTargetProgramLibraries string
	hostAbiTargetProgramOutput    string
}

const hostAbiTargetLibraries = "file,clock,random,cx-host-abi"

const hostAbiTargetRandomSource = `package main

import "sys/cx_host_abi"

func main() {
	first, error1 := cx_host_abi.random_number_generate_i64()
	second, error2 := cx_host_abi.random_number_generate_i64()
	printf("errors %d %d, two numbers differ %v\n", error1, error2, first != second)
}
`

// hostAbiTargetCommandsSource calls each command of definitions with inputs
// of 0 and tests that the host executes it.
func hostAbiTargetCommandsSource(definitions []cxabi.CxAbiCommandStructDefinition) string {
	var source strings.Builder
	source.WriteString("package main\n\nimport \"sys/cx_host_abi\"\n\nfunc main() {\n\tvar bytes [8]ui8\n")
	for index, definition := range definitions {
		number := strconv.Itoa(index)
		var inputs, outputs []string
		for range definition.CxAbiCommandStructDefinitionInputFieldNames {
			inputs = append(inputs, "0L")
		}
		switch {
		case definition.CxAbiCommandStructDefinitionTypeCode == cxabi.CxAbiCommandStructTypeCodeStringCreate:
			inputs = []string{`"a"`}
		case definition.CxAbiCommandStructDefinitionBytesFieldName != "":
			inputs = append(inputs, "bytes")
		}
		for output := range definition.CxAbiCommandStructDefinitionOutputFieldNames {
			outputs = append(outputs, "output"+number+"_"+strconv.Itoa(output))
		}
		function := strings.ReplaceAll(string(definition.CxAbiCommandStructDefinitionNameText), "-", "_")
		source.WriteString("\t" + strings.Join(append(outputs, "error"+number), ", ") + " := cx_host_abi." + function + "(" + strings.Join(inputs, ", ") + ")\n")
		source.WriteString("\ttest(error" + number + " == 9L, false, \"" + function + " is not executed\")\n")
	}
	source.WriteString("}\n")
	return source.String()
}

// hostAbiTargetPrograms returns the programs that every target runs with
// one result.
func hostAbiTargetPrograms(t *testing.T) []hostAbiTargetProgram {
	t.Helper()
	fileOutput, err := os.ReadFile("testdata/host-abi-file.txt")
	if err != nil {
		t.Fatal(err)
	}
	directoryOutput, err := os.ReadFile("testdata/host-abi-file-directory.txt")
	if err != nil {
		t.Fatal(err)
	}
	bytesOutput, err := os.ReadFile("testdata/host-abi-file-bytes.txt")
	if err != nil {
		t.Fatal(err)
	}
	programs := []hostAbiTargetProgram{
		{"test, string and buffer", testsProgramPathText("test-host-abi.cx"), "cx-host-abi", ""},
		{"file", testsProgramPathText("test-host-abi-file.cx"), "file,cx-host-abi", string(fileOutput)},
		{"file directory", testsProgramPathText("test-host-abi-file-directory.cx"), "file,cx-host-abi", string(directoryOutput)},
		{"file bytes", testsProgramPathText("test-host-abi-file-bytes.cx"), "file,cx-host-abi", string(bytesOutput)},
		{"clock wait", testsProgramPathText("test-host-abi-clock-wait.cx"), "clock", "waited 0\nwaited 1\nwaited 2\ndone\n"},
		{"clock read", hostAbiProgramWrite(t, hostAbiClockSource), "clock", ""},
		{"random", hostAbiProgramWrite(t, hostAbiTargetRandomSource), "random", "errors 0 0, two numbers differ true\n"},
		{"every command", hostAbiProgramWrite(t, hostAbiTargetCommandsSource(cxabi.CxAbiCommandStructDefinitionCxHostAbiTable[:])), hostAbiTargetLibraries, ""},
	}
	for index := range programs {
		if programs[index].hostAbiTargetProgramPath, err = filepath.Abs(programs[index].hostAbiTargetProgramPath); err != nil {
			t.Fatal(err)
		}
	}
	return programs
}
