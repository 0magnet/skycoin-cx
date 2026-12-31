package cx

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// cxProgramTestTimeout is how long one CX program may run.
const cxProgramTestTimeout = 5 * time.Minute

// cxProgramTestRunner runs CX programs of testsDirectory with cxExecutable,
// each as a subtest of t, and skips those outside sets.
type cxProgramTestRunner struct {
	t              *testing.T
	cxExecutable   string
	cxEnvironment  []string
	testsDirectory string
	sets           cxProgramTestSet
}

// TestIntegrationCxPrograms runs the CX programs of tests/ and the CX blocks
// of LanguageGuide.md and compares exit codes and output. The cx is the test
// binary or the one executionRecordsCxEnv names.
func TestIntegrationCxPrograms(t *testing.T) {
	testsDirectory, err := filepath.Abs(filepath.Join("..", "tests"))
	if err != nil {
		t.Fatal(err)
	}
	tests := cxProgramTestRunner{t: t, testsDirectory: testsDirectory, sets: cxProgramTestSetsParse(t, os.Getenv(cxProgramTestSetsEnv))}
	if cxExecutable := os.Getenv(executionRecordsCxEnv); cxExecutable != "" {
		tests.cxExecutable = filepath.ToSlash(cxExecutable)
	} else {
		cxExecutable, err := filepath.Abs(os.Args[0])
		if err != nil {
			t.Fatal(err)
		}
		tests.cxExecutable = filepath.ToSlash(cxExecutable)
		tests.cxEnvironment = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
	}
	programsOfTableCheck(tests)
	programsWritingFilesCheck(tests)
	programsOfGuideCheck(tests)
	programsOfCompoundTypesCheck(tests)
}

// programCheckExitCode runs cx with arguments, split at each space, and
// checks the exit code. description says what the test is for.
func (tests cxProgramTestRunner) programCheckExitCode(arguments string, exitCode int, description string) {
	tests.programCheck(arguments, "", exitCode, description, cxProgramTestSetStable, nil, nil)
}

// programCheckExitCodeInSets is programCheckExitCode for a test of sets.
func (tests cxProgramTestRunner) programCheckExitCodeInSets(arguments string, exitCode int, description string, sets cxProgramTestSet) {
	tests.programCheck(arguments, "", exitCode, description, sets, nil, nil)
}

// programCheckOutput also requires each of want in the output.
func (tests cxProgramTestRunner) programCheckOutput(arguments string, exitCode int, description string, want ...string) {
	tests.programCheck(arguments, "", exitCode, description, cxProgramTestSetStable, want, nil)
}

// programCheckOutputGui is programCheckOutput for a test that opens a window.
func (tests cxProgramTestRunner) programCheckOutputGui(arguments string, exitCode int, description string, want ...string) {
	tests.programCheck(arguments, "", exitCode, description, cxProgramTestSetGui, want, nil)
}

// programCheckOutputWithStandardInput pipes input to a program that exits
// with 0, and requires each of want in the output.
func (tests cxProgramTestRunner) programCheckOutputWithStandardInput(arguments string, input string, description string, want ...string) {
	tests.programCheck(arguments, input, valuetypes.CXSuccess, description, cxProgramTestSetStable, want, nil)
}

// programCheckOutputLacks also requires that none of absent is in the output.
func (tests cxProgramTestRunner) programCheckOutputLacks(arguments string, exitCode int, description string, absent ...string) {
	tests.programCheck(arguments, "", exitCode, description, cxProgramTestSetStable, nil, absent)
}

// compileErrorColumn matches the column of a file:line:column position, so a
// wanted or absent text written as file:line also matches with the column.
var compileErrorColumn = regexp.MustCompile(`(\.cx:\d+):\d+`)

// temporaryDirectoryNumber is what os.MkdirTemp adds to the folder names of
// these tests, which a subtest name leaves out.
var temporaryDirectoryNumber = regexp.MustCompile(`\b(file-write|guide-snippets|compound-types)-\d+`)

func (tests cxProgramTestRunner) programCheck(arguments string, input string, exitCode int, description string, sets cxProgramTestSet, want []string, absent []string) {
	subtestName := strings.ReplaceAll(arguments, tests.cxExecutable, "cx")
	subtestName = temporaryDirectoryNumber.ReplaceAllString(subtestName, "$1")
	tests.t.Run(strings.ReplaceAll(subtestName, "./", ""), func(t *testing.T) {
		if tests.sets&sets != sets {
			t.Skip(description)
		}
		ctx, cancel := context.WithTimeout(context.Background(), cxProgramTestTimeout)
		defer cancel()
		argumentTexts := strings.Split(arguments, " ")
		command := exec.CommandContext(ctx, tests.cxExecutable, argumentTexts...)
		command.Env = tests.cxEnvironment
		command.Dir = testsClassDirectoryFind(tests.testsDirectory, argumentTexts)
		command.Stdin = strings.NewReader(input)
		var stdout, stderr bytes.Buffer
		command.Stdout, command.Stderr = &stdout, &stderr
		err := command.Run()
		output := stdout.String() + "\n" + stderr.String()
		if ctx.Err() != nil {
			t.Fatalf("%s\ncx %s ran longer than %v", description, arguments, cxProgramTestTimeout)
		}
		var exitError *exec.ExitError
		if err != nil && !errors.As(err, &exitError) {
			t.Fatalf("%s\ncx %s: %v", description, arguments, err)
		}
		if got := command.ProcessState.ExitCode(); got != exitCode {
			t.Fatalf("%s\ncx %s exited with code %d, expected %d\n%s", description, arguments, got, exitCode, output)
		}
		outputWithoutColumns := compileErrorColumn.ReplaceAllString(output, "$1")
		for _, wantText := range want {
			if !strings.Contains(output, wantText) && !strings.Contains(outputWithoutColumns, wantText) {
				t.Fatalf("%s\nthe output of cx %s does not contain %q\n%s", description, arguments, wantText, output)
			}
		}
		for _, absentText := range absent {
			// An absent ":17 " names a line, not the column of another line.
			if strings.Contains(outputWithoutColumns, absentText) || compileErrorColumn.MatchString(absentText) && strings.Contains(output, absentText) {
				t.Fatalf("%s\nthe output of cx %s contains %q\n%s", description, arguments, absentText, output)
			}
		}
	})
}

// testsClassDirectoryNames are the folders of tests/ that hold the CX test
// programs by class, see docs/Testing.md.
var testsClassDirectoryNames = []string{"functional", "integration"}

// testsClassDirectoryFind returns the class folder of testsDirectory that
// holds the first program of arguments, else testsDirectory. A program runs
// in its folder, so the paths it prints and opens do not name the class.
func testsClassDirectoryFind(testsDirectory string, arguments []string) string {
	for _, argument := range arguments {
		if strings.HasPrefix(argument, "-") || strings.HasPrefix(argument, "+") || !(strings.HasSuffix(argument, ".cx") || strings.HasSuffix(argument, ".sh")) {
			continue
		}
		for _, className := range testsClassDirectoryNames {
			classDirectory := filepath.Join(testsDirectory, className)
			if _, err := os.Stat(filepath.Join(classDirectory, argument)); err == nil {
				return classDirectory
			}
		}
		return testsDirectory
	}
	return testsDirectory
}

// programsTemporaryDirectoryMake makes a folder inside parent, since a
// program names it relative to the folder it runs in, and removes it at the
// end of the test.
func programsTemporaryDirectoryMake(t *testing.T, parent string, namePrefix string) string {
	t.Helper()
	directory, err := os.MkdirTemp(parent, namePrefix)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(directory); err != nil {
			t.Error(err)
		}
	})
	return directory
}

// testsBenchmarksDirectoryName is the folder of tests/ whose CX programs run
// for seconds and are no tests, so the walks over tests/ leave it out.
const testsBenchmarksDirectoryName = "benchmarks"
