package cx

import (
	"os"
	"strings"
	"testing"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// Every target runs the commands of sys/cx_host_abi with one result, or refuses
// each of them with a clear error, as the table of docs/CxHostAbi.md says.
func TestIntegrationHostAbiTargets(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the runners of every target")
	}
	page, err := os.ReadFile("../docs/CxHostAbi.md")
	if err != nil {
		t.Fatal(err)
	}
	programs := hostAbiTargetPrograms(t)
	without := hostAbiTargetProgram{hostAbiTargetProgramName: "no command", hostAbiTargetProgramPath: hostAbiProgramWrite(t, "package main\n\nfunc main() {\n\tprintf(\"no command\\n\")\n}\n"), hostAbiTargetProgramOutput: "no command\n"}
	for _, target := range hostAbiTargets(t, t.TempDir()) {
		t.Run(strings.Trim(target.hostAbiTargetName, "`"), func(t *testing.T) {
			row := "| " + target.hostAbiTargetName + " | yes |"
			if target.hostAbiTargetRefusal != "" {
				row = "| " + target.hostAbiTargetName + " | no, refused |"
				hostAbiTargetRefusalCheck(t, target)
			}
			if !strings.Contains(string(page), row) {
				t.Errorf("docs/CxHostAbi.md has no row %q", row)
			}
			if target.hostAbiTargetToolMissing != "" {
				t.Skipf("this computer has no %s to run a program for %s", target.hostAbiTargetToolMissing, target.hostAbiTargetName)
			}
			hostAbiTargetProgramCheck(t, target, without)
			if target.hostAbiTargetRefusal == "" {
				for _, program := range programs {
					hostAbiTargetProgramCheck(t, target, program)
				}
			}
		})
	}
}

func hostAbiTargetProgramCheck(t *testing.T, target hostAbiTarget, program hostAbiTargetProgram) {
	t.Helper()
	run := target.hostAbiTargetRun(t, t.TempDir(), program)
	if run.exitCode != valuetypes.CXSuccess || string(run.stdout) != program.hostAbiTargetProgramOutput {
		line, got, want := executionRecordFirstDifference(run.stdout, []byte(program.hostAbiTargetProgramOutput))
		t.Errorf("%s: exit %d, line %d is %q, want %q\n%s", program.hostAbiTargetProgramName, run.exitCode, line, got, want, run.stderr)
	}
}

// hostAbiTargetRefusalCheck fails once target takes one of the commands, so
// that whoever adds a command also updates the table of targets.
func hostAbiTargetRefusalCheck(t *testing.T, target hostAbiTarget) {
	t.Helper()
	for index, definition := range cxabi.CxAbiCommandStructDefinitionCxHostAbiTable {
		program := hostAbiTargetProgram{hostAbiTargetProgramPath: hostAbiProgramWrite(t, hostAbiTargetCommandsSource(cxabi.CxAbiCommandStructDefinitionCxHostAbiTable[index:index+1])), hostAbiTargetProgramLibraries: hostAbiTargetLibraries}
		run := target.hostAbiTargetRun(t, t.TempDir(), program)
		if run.exitCode != valuetypes.CXCompilationError || !strings.Contains(string(run.stderr), target.hostAbiTargetRefusal) {
			t.Errorf("%s no longer refuses %s with %q. If it runs the command, update hostAbiTargets and docs/CxHostAbi.md. Exit %d\n%s%s", target.hostAbiTargetName, definition.CxAbiCommandStructDefinitionNameText, target.hostAbiTargetRefusal, run.exitCode, run.stdout, run.stderr)
		}
	}
}
