package testrunner

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type CxTestExecutor struct {
	// VIOLATION: pointer at rest; becomes TestConfigGid in phase 3.
	cfg                            *CxTestExecutorOptions
	CxTestExecutorTestCount        int
	CxTestExecutorTestPassedCount  int
	CxTestExecutorTestSkippedCount int
}

func CxTestExecutorMakeFof(cfg *CxTestExecutorOptions) *CxTestExecutor {
	return &CxTestExecutor{
		cfg: cfg,
	}
}

func (t *CxTestExecutor) CxTestWithExitCodeExecuteFon(args CommandLineText, exitCode int, desc TestDescriptionText) {
	t.CxTestWithFlagsExecuteFon(args, exitCode, desc, TestStable, t.cfg.CxTestExecutorOptionsTimeoutDefaultInSeconds)
}

// CxTestWithRequiredOutputTextExecuteFon is CxTestWithExitCodeExecuteFon that also requires each of want to appear in the output.
func (t *CxTestExecutor) CxTestWithRequiredOutputTextExecuteFon(args CommandLineText, exitCode int, desc TestDescriptionText, want ...OutputMatchText) {
	t.runEx(args, "", exitCode, desc, TestStable, t.cfg.CxTestExecutorOptionsTimeoutDefaultInSeconds, want, nil)
}

// CxTestWithRequiredOutputTextAndStandardInputExecuteFon is CxTestWithRequiredOutputTextExecuteFon with input piped to the program's stdin.
func (t *CxTestExecutor) CxTestWithRequiredOutputTextAndStandardInputExecuteFon(args CommandLineText, input StandardInputText, exitCode int, desc TestDescriptionText, want ...OutputMatchText) {
	t.runEx(args, input, exitCode, desc, TestStable, t.cfg.CxTestExecutorOptionsTimeoutDefaultInSeconds, want, nil)
}

// CxTestWithForbiddenOutputTextExecuteFon is CxTestWithExitCodeExecuteFon that also requires none of missing to appear in the output.
func (t *CxTestExecutor) CxTestWithForbiddenOutputTextExecuteFon(args CommandLineText, exitCode int, desc TestDescriptionText, missing ...OutputMatchText) {
	t.runEx(args, "", exitCode, desc, TestStable, t.cfg.CxTestExecutorOptionsTimeoutDefaultInSeconds, nil, missing)
}

// CxTestWithRequiredOutputTextAndFlagsExecuteFon is CxTestWithRequiredOutputTextExecuteFon for the test sets in filter.
func (t *CxTestExecutor) CxTestWithRequiredOutputTextAndFlagsExecuteFon(args CommandLineText, exitCode int, desc TestDescriptionText, filter TestFlagBits, want ...OutputMatchText) {
	t.runEx(args, "", exitCode, desc, filter, t.cfg.CxTestExecutorOptionsTimeoutDefaultInSeconds, want, nil)
}

func (t *CxTestExecutor) CxTestWithFlagsExecuteFon(args CommandLineText, exitCode int, desc TestDescriptionText, filter TestFlagBits, timeoutSeconds int) {
	t.runEx(args, "", exitCode, desc, filter, timeoutSeconds, nil, nil)
}

func (t *CxTestExecutor) runEx(args CommandLineText, input StandardInputText, exitCode int, desc TestDescriptionText, filter TestFlagBits, timeoutSeconds int, want []OutputMatchText, missing []OutputMatchText) {
	if timeoutSeconds == 0 {
		timeoutSeconds = t.cfg.CxTestExecutorOptionsTimeoutDefaultInSeconds
	}

	// A test runs only when every set it belongs to is enabled.
	if !TestFlagBitsAllSetCheckFof(t.cfg.CxTestExecutorOptionsTestFlagBits, filter) {
		if TestFlagBitsSetCheckFof(t.cfg.CxTestExecutorOptionsLogFlagBits, TestLogFlagBitsSkip) {
			fmt.Printf("#--- | SKIPPED | na | '%s' | na | na | %s\\n", args, desc)
		}

		t.CxTestExecutorTestSkippedCount = t.CxTestExecutorTestSkippedCount + 1
		return
	}

	start := time.Now().Unix()
	argumentTexts := strings.Split(string(args), " ")
	out, stderr, err := runCmd(t.cfg.CxTestExecutorOptionsCxExecutablePath, argumentTexts, input, TestClassDirectoryPathFindFof(t.cfg.CxTestExecutorOptionsWorkingDirectoryPath, argumentTexts), timeoutSeconds)
	end := time.Now().Unix()

	timing := "na"
	if TestFlagBitsSetCheckFof(t.cfg.CxTestExecutorOptionsLogFlagBits, TestLogFlagBitsTime) {
		timing = fmt.Sprintf("%dms", end-start)
	}

	t.CxTestExecutorTestCount += 1

	var ec int
	if err != nil {
		if err == context.DeadlineExceeded {
			fmt.Printf("#%s%d | FAILED  | %s | '%s' | exec.Command timeout\n",
				padding(t), t.CxTestExecutorTestCount, timing, args)
			return
		}

		exitError, ok := err.(*exec.ExitError)
		if !ok {
			fmt.Printf("#%s%d | FAILED  | %s | '%s' | %v\n",
				padding(t), t.CxTestExecutorTestCount, timing, args, err)
			return
		}
		ec = exitError.ExitCode()
	}

	if ec != exitCode {
		if TestFlagBitsSetCheckFof(t.cfg.CxTestExecutorOptionsLogFlagBits, TestLogFlagBitsFail) {
			fmt.Printf("#%s%d | FAILED  | %s | '%s' | exec.Command exited with code %d, expected %d\n",
				padding(t), t.CxTestExecutorTestCount, timing, args, ec, exitCode)
		}

		if TestFlagBitsSetCheckFof(t.cfg.CxTestExecutorOptionsLogFlagBits, TestLogFlagBitsStderr) {
			fmt.Printf("#%s%d | Stderr: %v, %v\n",
				padding(t), t.CxTestExecutorTestCount, string(out), string(stderr))
		}
		return
	}

	output := string(out) + "\n" + string(stderr)
	fileLineOutput := compileErrorColumn.ReplaceAllString(output, "$1")
	for _, w := range want {
		if !strings.Contains(output, string(w)) && !strings.Contains(fileLineOutput, string(w)) {
			if TestFlagBitsSetCheckFof(t.cfg.CxTestExecutorOptionsLogFlagBits, TestLogFlagBitsFail) {
				fmt.Printf("#%s%d | FAILED  | %s | '%s' | output does not contain %q\n",
					padding(t), t.CxTestExecutorTestCount, timing, args, w)
			}
			return
		}
	}

	for _, absent := range missing {
		// A missing ":17 " names a line, not the column of another line.
		if strings.Contains(fileLineOutput, string(absent)) || (compileErrorColumn.MatchString(string(absent)) && strings.Contains(output, string(absent))) {
			if TestFlagBitsSetCheckFof(t.cfg.CxTestExecutorOptionsLogFlagBits, TestLogFlagBitsFail) {
				fmt.Printf("#%s%d | FAILED  | %s | '%s' | output contains %q\n",
					padding(t), t.CxTestExecutorTestCount, timing, args, absent)
			}
			return
		}
	}

	if TestFlagBitsSetCheckFof(t.cfg.CxTestExecutorOptionsLogFlagBits, TestLogFlagBitsSuccess) {
		fmt.Printf("#%s%d | SUCCESS | %s | '%s' | expected %d | got %d \n",
			padding(t), t.CxTestExecutorTestCount, timing, args, exitCode, ec)
	}
	t.CxTestExecutorTestPassedCount += 1
}

func runCmd(path ExecutablePathText, args []string, input StandardInputText, dir DirectoryPathText, timeoutSeconds int) (stdout []byte, stderr []byte, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSeconds)*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, string(path), args...)
	cmd.Dir = string(dir)
	cmd.Stdin = strings.NewReader(string(input))
	var stderrBuffer bytes.Buffer
	cmd.Stderr = &stderrBuffer
	stdout, err = cmd.Output()
	if ctx.Err() == context.DeadlineExceeded {
		return stdout, stderrBuffer.Bytes(), ctx.Err()
	}
	return stdout, stderrBuffer.Bytes(), err
}

func padding(t *CxTestExecutor) string {
	var padding string
	if t.CxTestExecutorTestCount < 10 {
		padding = "  "
	} else if t.CxTestExecutorTestCount < 100 {
		padding = " "
	}
	return padding
}

// compileErrorColumn matches the column of a file:line:column position, so a
// want or missing text written as file:line also matches with the column.
var compileErrorColumn = regexp.MustCompile(`(\.cx:\d+):\d+`)

// TestClassDirectoryNames are the folders of tests/ that hold the CX test
// programs by class, see docs/Testing.md.
var TestClassDirectoryNames = []DirectoryPathText{"functional", "integration"}

// TestClassDirectoryPathFindFof returns the class folder of testsDirectory that
// holds the first program of argumentTexts, else testsDirectory. A program
// runs in its folder, so the paths it prints and opens do not name the class.
func TestClassDirectoryPathFindFof(testsDirectory DirectoryPathText, argumentTexts []string) DirectoryPathText {
	for _, argumentText := range argumentTexts {
		if strings.HasPrefix(argumentText, "-") || strings.HasPrefix(argumentText, "+") || !(strings.HasSuffix(argumentText, ".cx") || strings.HasSuffix(argumentText, ".sh")) {
			continue
		}
		for _, className := range TestClassDirectoryNames {
			classDirectory := filepath.Join(string(testsDirectory), string(className))
			if _, err := os.Stat(filepath.Join(classDirectory, argumentText)); err == nil {
				return DirectoryPathText(classDirectory)
			}
		}
		return testsDirectory
	}
	return testsDirectory
}
