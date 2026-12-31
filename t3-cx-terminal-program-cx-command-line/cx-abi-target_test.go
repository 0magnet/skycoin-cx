package cx

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	syspackages "github.com/skycoin/skycoin-cx/t0-cx-compiler-built-in-package-names"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// hostAbiTarget is one way to run a program that calls sys/cx_host_abi. Its
// name is that of the table "Where it runs" of docs/CxHostAbi.md.
type hostAbiTarget struct {
	hostAbiTargetName string
	// hostAbiTargetRefusal is in the error of a target that runs no command of
	// the host ABI, "" for a target that runs them all.
	hostAbiTargetRefusal string
	// hostAbiTargetToolMissing says which tool this computer lacks, "" for none.
	hostAbiTargetToolMissing string
	// hostAbiTargetRun runs the program in the empty directory sandbox. A
	// refused build is the run it returns.
	hostAbiTargetRun func(t *testing.T, sandbox string, program hostAbiTargetProgram) executionRecordRun
}

// hostAbiTargets returns every target. The tools of the targets that need one
// are built into dir.
func hostAbiTargets(t *testing.T, dir string) []hostAbiTarget {
	t.Helper()
	targets := []hostAbiTarget{
		{hostAbiTargetName: "old loop", hostAbiTargetRun: hostAbiTargetLoopRunMake("old")},
		{hostAbiTargetName: "vm", hostAbiTargetRun: hostAbiTargetLoopRunMake("vm")},
		{hostAbiTargetName: "output file and replay", hostAbiTargetRun: hostAbiTargetReplayRun},
		{hostAbiTargetName: "host in memory", hostAbiTargetRun: hostAbiTargetSandboxMemoryRun},
	}
	for _, libraries := range [][]syspackages.PackageLibraryName{nil, {"file"}} {
		buildTestCore(t, dir, libraries...)
	}
	targets = append(targets, hostAbiTarget{hostAbiTargetName: "`cx build`", hostAbiTargetRun: hostAbiTargetBuildRunMake("", "--core", dir)})

	native := hostAbiTarget{hostAbiTargetName: "`cx build --target=llvm`", hostAbiTargetRefusal: buildLlvmHostAbiRefusal, hostAbiTargetRun: hostAbiTargetBuildRunMake("", "--target="+buildTargetLlvm)}
	if buildLlvmClang() == "" {
		native.hostAbiTargetToolMissing = "clang"
	}
	imageCore := executionRecordImageCore(t, dir)
	image := hostAbiTarget{hostAbiTargetName: "`cx build --target=image`", hostAbiTargetRefusal: "which cx-core-image does not", hostAbiTargetRun: hostAbiTargetBuildRunMake(imageCore, "--target="+buildTargetImage)}

	wasm := hostAbiTarget{hostAbiTargetName: "js/wasm"}
	if node, err := exec.LookPath("node"); err != nil {
		wasm.hostAbiTargetToolMissing = "node"
	} else {
		wasm.hostAbiTargetRun = hostAbiTargetWasmRunMake(t, dir, node)
	}
	return append(targets, native, image, wasm)
}

// hostAbiTargetLoopRunMake runs cx on the loop of executor.
func hostAbiTargetLoopRunMake(executor string) func(*testing.T, string, hostAbiTargetProgram) executionRecordRun {
	return func(t *testing.T, sandbox string, program hostAbiTargetProgram) executionRecordRun {
		return hostAbiTargetCxRun(t, sandbox, "--executor="+executor, "--enable="+program.hostAbiTargetProgramLibraries, program.hostAbiTargetProgramPath)
	}
}

func hostAbiTargetCxRun(t *testing.T, directory string, arguments ...string) executionRecordRun {
	return executionRecordProcess(t, os.Args[0], []string{"CX_TEST_RUN_MAIN=1"}, directory, "", arguments...)
}

// hostAbiTargetReplayRun writes the output file of a run on vm and returns its replay on the old
// loop in another directory, which must print the same.
func hostAbiTargetReplayRun(t *testing.T, sandbox string, program hostAbiTargetProgram) executionRecordRun {
	outputFile := filepath.Join(t.TempDir(), "run.cxabi")
	enable := "--enable=" + program.hostAbiTargetProgramLibraries
	firstRun := hostAbiTargetCxRun(t, sandbox, "--executor=vm", enable, "--host-abi-record="+outputFile, program.hostAbiTargetProgramPath)
	replaySandbox := t.TempDir()
	replayed := hostAbiTargetCxRun(t, replaySandbox, "--executor=old", enable, "--host-abi-replay="+outputFile, program.hostAbiTargetProgramPath)
	if string(replayed.stdout) != string(firstRun.stdout) || replayed.exitCode != firstRun.exitCode {
		t.Errorf("the replay gives exit %d and\n%s\nthe first run exit %d and\n%s", replayed.exitCode, replayed.stdout, firstRun.exitCode, firstRun.stdout)
	}
	if entries, err := os.ReadDir(replaySandbox); err != nil || len(entries) != 0 {
		t.Errorf("the replay left %d files, %v", len(entries), err)
	}
	return replayed
}

// hostAbiTargetBuildRunMake builds the program with cx build and arguments and
// runs the output, with runner when it is not executable itself.
func hostAbiTargetBuildRunMake(runner string, arguments ...string) func(*testing.T, string, hostAbiTargetProgram) executionRecordRun {
	return func(t *testing.T, sandbox string, program hostAbiTargetProgram) executionRecordRun {
		output := filepath.Join(t.TempDir(), "program")
		if runtime.GOOS == "windows" {
			output += ".exe"
		}
		build := append([]string{buildCommand}, arguments...)
		if program.hostAbiTargetProgramLibraries != "" {
			build = append(build, "--enable="+program.hostAbiTargetProgramLibraries)
		}
		built := hostAbiTargetCxRun(t, sandbox, append(build, "-o", output, program.hostAbiTargetProgramPath)...)
		if built.exitCode != valuetypes.CXSuccess {
			if _, err := os.Stat(output); err == nil {
				t.Error("the refused build left its output")
			}
			return built
		}
		if runner != "" {
			return executionRecordProcess(t, runner, nil, sandbox, "", output)
		}
		return executionRecordProcess(t, output, nil, sandbox, "")
	}
}

// hostAbiTargetWasmRunMake builds cx for js/wasm and runs it under node. Its files
// are in memory.
func hostAbiTargetWasmRunMake(t *testing.T, dir string, node string) func(*testing.T, string, hostAbiTargetProgram) executionRecordRun {
	t.Helper()
	executable := filepath.Join(dir, "cx.wasm")
	build := exec.Command("go", "build", "-o", executable, "..")
	build.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build of cx.wasm: %v\n%s", err, out)
	}
	root, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	launcher := filepath.Join(strings.TrimSpace(string(root)), "lib", "wasm", "wasm_exec_node.js")
	return func(t *testing.T, sandbox string, program hostAbiTargetProgram) executionRecordRun {
		// A relative path is the same on every system that runs node.
		source, err := os.ReadFile(program.hostAbiTargetProgramPath)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(sandbox, "p.cx"), source, 0o600); err != nil {
			t.Fatal(err)
		}
		var runs [2]executionRecordRun
		// wasm_exec.js refuses a long environment, such as that of Windows in CI.
		environment := []string{"HOME=" + sandbox, "TEMP=" + sandbox, "TMPDIR=" + sandbox}
		for index, executor := range []string{"old", "vm"} {
			runs[index] = executionRecordProcessEnvironment(t, node, environment, sandbox, "", launcher, executable, "--executor="+executor, "--enable="+program.hostAbiTargetProgramLibraries, "p.cx")
		}
		if fmt.Sprint(runs[0]) != fmt.Sprint(runs[1]) {
			t.Errorf("the old loop gives exit %d and\n%s%s\nvm exit %d and\n%s%s", runs[0].exitCode, runs[0].stdout, runs[0].stderr, runs[1].exitCode, runs[1].stdout, runs[1].stderr)
		}
		return runs[1]
	}
}
