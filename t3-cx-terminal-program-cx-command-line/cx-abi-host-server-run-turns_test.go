package cx

import (
	"runtime"
	"strings"
	"testing"
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	cxabihostserver "github.com/skycoin/skycoin-cx/t2-cx-operating-system-access-abi-server-for-several-agents"
)

// serverRunTurnsTestPrintSource prints 32 lines over several turns and ends.
const serverRunTurnsTestPrintSource = `package main

func main() {
	var sum i64
	for line := 0; line < 32; line++ {
		for count := 0; count < 8192; count++ {
			sum = sum + 1L
		}
		printf("line %d sum %d\n", line, sum)
	}
}
`

// serverRunTurnsTestRecursionSource calls itself without a loop for longer than a turn.
const serverRunTurnsTestRecursionSource = `package main

func fibonacci(number i64) (sum i64) {
	sum = number
	if number > 1L {
		sum = fibonacci(number - 1L) + fibonacci(number - 2L)
	}
}

func main() {
	printf("%d\n", fibonacci(23L))
}
`

// serverRunTurnsTestPrinted runs source alone, on vm or on the old loop.
func serverRunTurnsTestPrinted(t *testing.T, source string, executor string) string {
	t.Helper()
	var printed strings.Builder
	if code := SourceFilesExecuteFon([]string{"--enable=" + cxAbiHostServerLibraries, "--executor=" + executor}, SourceFilesExecuteOptions{SourceFilesExecuteOptionsSourceText: source, SourceFilesExecuteOptionsStdoutWriter: &printed}); code != valuetypes.CXSuccess {
		t.Fatalf("exit %d", code)
	}
	return printed.String()
}

// With one processor and many endless programs the server answers each command soon, and the
// programs that end still get their turns and print what they print alone.
func TestIntegrationServerCommandsWhileProgramsRun(t *testing.T) {
	const endlessCount, commandCount = 32, 16
	sources := []string{serverRunTurnsTestPrintSource, serverRunTurnsTestRecursionSource}
	var want []string
	for _, source := range sources {
		want = append(want, serverRunTurnsTestPrinted(t, source, "auto"))
	}
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	address, keys := serverCommandTestStart(t, 1, endlessCount+len(sources))
	agent := serverCommandTestAgentConnect(t, address, keys[0])
	var endless int64
	for range endlessCount {
		endless = agent.serverCommandTestAgentHostStateCreate(t, 1)
		agent.serverCommandTestAgentRunStart(t, endless, serverCommandTestLoopSource)
	}
	var gids []int64
	for _, source := range sources {
		gids = append(gids, agent.serverCommandTestAgentHostStateCreate(t, 1))
		agent.serverCommandTestAgentRunStart(t, gids[len(gids)-1], source)
	}
	for index, gid := range gids {
		if exitCode, printed := agent.serverCommandTestAgentRunEnd(t, gid); exitCode != valuetypes.CXSuccess || printed != want[index] {
			t.Errorf("exit %d, printed\n%s\nwant\n%s", exitCode, printed, want[index])
		}
	}
	start := time.Now()
	for range commandCount {
		agent.serverCommandTestAgentOutputWant(t, cxabi.CxAbiCommandStructErrorCodeCxIrRunNotEnded, cxabihostserver.CxAbiHostServerCommandStructTypeCodeCxIrRunStartFromCxSource, 0, nil, endless, 0)
	}
	// Each program in turn ahead of a command would take the time of endlessCount turns.
	average := time.Since(start) / commandCount
	t.Logf("a command takes %v", average)
	if limit := endlessCount / 2 * cxabihostserver.CxIrRunTurnMilliseconds * time.Millisecond; average > limit {
		t.Errorf("a command takes %v on average, want at most %v", average, limit)
	}
}

// The old loop gives up its turn too, and the turns change nothing that a program prints.
func TestIntegrationRunTurnsOldLoop(t *testing.T) {
	want := serverRunTurnsTestPrinted(t, serverRunTurnsTestPrintSource, "old")
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	turns := cxabihostserver.CxIrRunTurnQueueMake()
	printed := make(chan string)
	for index := range 4 {
		go func() {
			var text strings.Builder
			executor := [...]string{"old", "vm"}[index%2]
			SourceFilesExecuteFon([]string{"--executor=" + executor}, SourceFilesExecuteOptions{SourceFilesExecuteOptionsSourceText: serverRunTurnsTestPrintSource, SourceFilesExecuteOptionsStdoutWriter: &text, SourceFilesExecuteOptionsCxIrRunTurnQueue: turns})
			printed <- text.String()
		}()
	}
	for range 4 {
		if text := <-printed; text != want {
			t.Errorf("printed\n%s\nwant\n%s", text, want)
		}
	}
}
