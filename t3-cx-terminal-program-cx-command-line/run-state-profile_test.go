package cx

import (
	"bytes"
	"strings"
	"testing"
	"time"

	runstate "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-state-outside-memory"
)

// The counts of a run name each state it entered on both loops, and the time
// of a wait is the time that the host held the program.
func TestFunctionalRunStateProfile(t *testing.T) {
	const holdNanoseconds = int64(50 * time.Millisecond)
	for _, executor := range []string{"old", "vm"} {
		t.Run(executor, func(t *testing.T) {
			dir := t.TempDir()
			program := programRunTestProgramWrite(t, dir, "profile.cx", `package main

import "sys/osproc"
import "sys/time"

func main() {
	var now i64
	for i := 0; i < 10; i++ {
		now = time.ClockWallReadNanosecondsSince1970()
	}
	var text str
	for i := 0; i < 20000; i++ {
		text = sprintf("%d %s", i, "garbage of the heap that the collector takes away again")
	}
	var runError i32
	var exitCode i32
	var output str
	runError, exitCode, output = osproc.CommandExecuteWithJoinedOutput("held", 0, 0, "")
	printf("%s\n", text)
}
`)
			reader := SourceFilesExecuteStateReader{SourceFilesExecuteStateReaderCounted: true}
			var stdout, stderr bytes.Buffer
			code := SourceFilesExecuteFon([]string{"--executor=" + executor, "--heap-initial=64K", "--enable=clock,osproc", "--sandbox=" + dir, program}, SourceFilesExecuteOptions{
				SourceFilesExecuteOptionsStdoutWriter: &stdout, SourceFilesExecuteOptionsStderrWriter: &stderr, SourceFilesExecuteOptionsStateReader: &reader,
				SourceFilesExecuteOptionsOsprocCommandRun: func([]byte, int32, int32, []byte) (int32, int32, []byte) {
					time.Sleep(time.Duration(holdNanoseconds))
					return 0, 0, nil
				},
			})
			if code != 0 {
				t.Fatalf("exit code %d: %s%s", code, stdout.String(), stderr.String())
			}
			for state, want := range map[runstate.CxRunStateCode]uint64{
				runstate.CxRunStateCodeNotStarted:         1,
				runstate.CxRunStateCodeHostCommandExecute: 10,
				runstate.CxRunStateCodeHostAnswerWait:     1,
				runstate.CxRunStateCodeEndedReturn:        1,
			} {
				if entryCount, _ := reader.SourceFilesExecuteStateReaderCountReadFof(state); entryCount != want {
					t.Errorf("%s entered %d times, want %d", runstate.CxRunStateCodeNameOf(state), entryCount, want)
				}
			}
			if entryCount, _ := reader.SourceFilesExecuteStateReaderCountReadFof(runstate.CxRunStateCodeHeapCollect); entryCount == 0 {
				t.Error("heap-collect never entered")
			}
			if _, nanoseconds := reader.SourceFilesExecuteStateReaderCountReadFof(runstate.CxRunStateCodeHostAnswerWait); nanoseconds < holdNanoseconds {
				t.Errorf("host-answer-wait for %d ns, want at least %d", nanoseconds, holdNanoseconds)
			}
			var printed bytes.Buffer
			runStateProfilePrint(&printed, reader.sourceFilesExecuteStateReaderState.Load())
			if !strings.Contains(printed.String(), "run host-command-execute : 10 times, ") || strings.Contains(printed.String(), "input-wait") {
				t.Errorf("printed %q", printed.String())
			}
		})
	}
}

// A run without counts reads no clock and gives 0.
func TestFunctionalRunStateProfileOff(t *testing.T) {
	dir := t.TempDir()
	program := programRunTestProgramWrite(t, dir, "off.cx", "package main\n\nfunc main() {\n}\n")
	var reader SourceFilesExecuteStateReader
	SourceFilesExecuteFon([]string{"--sandbox=" + dir, program}, SourceFilesExecuteOptions{SourceFilesExecuteOptionsStateReader: &reader})
	if entryCount, nanoseconds := reader.SourceFilesExecuteStateReaderCountReadFof(runstate.CxRunStateCodeInstructionsExecute); entryCount != 0 || nanoseconds != 0 {
		t.Errorf("%d times, %d ns", entryCount, nanoseconds)
	}
}
