package cx

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"flag"
	"io"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
	cxabihostfilesinmemory "github.com/skycoin/skycoin-cx/t2-cx-host-cxabihostfilesinmemory"
	cxabihostserver "github.com/skycoin/skycoin-cx/t3-cx-host-cxabihostserver"
)

// serverCommandTestSource prints random numbers and times, writes the last number to the
// file "same" and reads it back, 200 times. Every environment uses the same names.
const serverCommandTestSource = `package main

import "sys/cx_host_abi"
import "sys/os"

func main() {
	global cx_host_abi.byte_buffer_memory
	var number i64
	var nanoseconds i64
	var file i64
	var count i64
	var error i64
	var errors i64
	var sum i64
	printf("the file is here before: %v\n", os.FileOpenWithReadAccess("same") >= 0)
	path, error1 := cx_host_abi.string_create("same")
	buffer, address, error2 := cx_host_abi.byte_buffer_create(1L)
	errors = error1 + error2
	for i := 0; i < 200; i++ {
		number, error = cx_host_abi.random_number_generate_i64()
		errors = errors + error
		nanoseconds, error = cx_host_abi.clock_wall_read_nanoseconds()
		errors = errors + error
		cx_host_abi.byte_buffer_memory[address] = i64.ui8(number % 128L)
		sum = sum + number % 1000L + nanoseconds % 1000000L + ui8.i64(cx_host_abi.byte_buffer_memory[address])
		file, error = cx_host_abi.os_file_create(path)
		errors = errors + error
		count, error = cx_host_abi.os_file_descriptor_write_bytes_from_byte_buffer(file, 0L, buffer, 0L, 1L)
		errors = errors + error + cx_host_abi.os_file_descriptor_close(file)
		cx_host_abi.byte_buffer_memory[address] = 0UB
		file, error = cx_host_abi.os_file_open_with_read_access(path)
		errors = errors + error
		count, error = cx_host_abi.os_file_descriptor_read_bytes_to_byte_buffer(file, 0L, buffer, 0L, 1L)
		errors = errors + error + cx_host_abi.os_file_descriptor_close(file)
		test(cx_host_abi.byte_buffer_memory[address], i64.ui8(number % 128L), "the byte of another environment")
	}
	printf("errors %d, sum %d, last %d at %d\n", errors, sum, number, nanoseconds)
}
`

const serverCommandTestLoopSource = `package main

func main() {
	var count i64
	for true {
		count = count + 1L
	}
}
`

// serverCommandTestStart starts cx abi-host-server and returns its address and keys.
func serverCommandTestStart(t testing.TB, agents int, environments int) (string, [][]byte) {
	t.Helper()
	commandLine := flag.NewFlagSet("", flag.ContinueOnError)
	flags := cxAbiHostServerFlagsDefine(commandLine)
	if err := commandLine.Parse([]string{"--agents=" + strconv.Itoa(agents), "--environments=" + strconv.Itoa(environments)}); err != nil {
		t.Fatal(err)
	}
	stop, cancel := context.WithCancel(context.Background())
	output, outputWriter := io.Pipe()
	ended := make(chan error, 1)
	go func() { ended <- cxAbiHostServerServe(stop, flags, outputWriter) }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-ended:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(time.Minute):
			t.Error("the server does not end")
		}
	})
	lines := bufio.NewScanner(output)
	lines.Scan()
	address := lines.Text()
	keys := make([][]byte, agents)
	for index := range keys {
		lines.Scan()
		key, err := hex.DecodeString(lines.Text())
		if err != nil || len(key) != cxabihostserver.CxAbiHostServerAgentKeySizeBytes {
			t.Fatalf("key %q, %v", lines.Text(), err)
		}
		keys[index] = key
	}
	return address, keys
}

// Three agents run CX code in four environments at once. Equal seeds print the same, as a
// run outside of the server does, and no agent reaches the environment of another one.
func TestIntegrationServerAgentsEnvironments(t *testing.T) {
	address, keys := serverCommandTestStart(t, 3, 4)
	var agents []*serverCommandTestAgent
	for _, key := range keys {
		agents = append(agents, serverCommandTestAgentConnect(t, address, key))
	}
	environments := []struct {
		agent        *serverCommandTestAgent
		randomSeed   int64
		hostStateGid int64
	}{{agent: agents[0], randomSeed: 7}, {agent: agents[0], randomSeed: 8}, {agent: agents[1], randomSeed: 7}, {agent: agents[2], randomSeed: 7}}
	for index := range environments {
		environment := &environments[index]
		environment.hostStateGid = environment.agent.serverCommandTestAgentHostStateCreate(t, environment.randomSeed)
	}
	agents[2].serverCommandTestAgentOutputWant(t, cxabi.CxAbiCommandStructErrorCodeHostStateMngFull, cxabihostserver.CxAbiHostServerCommandStructTypeCodeHostStateCreate, 1, nil, 1, 1)
	var firstPrinted []string
	for round := range 2 {
		for _, environment := range environments {
			environment.agent.serverCommandTestAgentRunStart(t, environment.hostStateGid, serverCommandTestSource)
		}
		var printed []string
		for _, environment := range environments {
			exitCode, text := environment.agent.serverCommandTestAgentRunEnd(t, environment.hostStateGid)
			if exitCode != valuetypes.CXSuccess || !strings.Contains(text, "errors 0,") || strings.Contains(text, "before: true") != (round == 1) {
				t.Errorf("round %d: exit %d\n%s", round, exitCode, text)
			}
			printed = append(printed, text)
		}
		if printed[0] != printed[2] || printed[0] != printed[3] || printed[0] == printed[1] {
			t.Errorf("round %d: the environments with the seeds 7, 8, 7 and 7 print\n%s", round, strings.Join(printed, ""))
		}
		if round == 0 {
			firstPrinted = printed
		} else if printed[0] == firstPrinted[0] {
			t.Error("the second run gets the random numbers of the first one")
		}
	}
	for _, commandType := range []cxabi.CxAbiCommandStructTypeCode{cxabihostserver.CxAbiHostServerCommandStructTypeCodeCxIrRunReadPrintedBytes, cxabihostserver.CxAbiHostServerCommandStructTypeCodeCxIrRunStartFromCxSource, cxabihostserver.CxAbiHostServerCommandStructTypeCodeHostStateRemove} {
		agents[1].serverCommandTestAgentOutputWant(t, cxabi.CxAbiCommandStructErrorCodeHostStateGidInvalid, commandType, 3, nil, environments[0].hostStateGid)
	}
	options := cxabihostfilesinmemory.CxAbiHostFilesInMemoryOptions{CxAbiHostFilesInMemoryOptionsClockWallStartNanoseconds: 1700000000000000000}
	options.CxAbiHostFilesInMemoryOptionsRandomSeed[0] = 7
	outside := sandboxMemoryTestRun(t, options, t.TempDir(), hostAbiProgramWrite(t, serverCommandTestSource), "--enable="+cxAbiHostServerLibraries)
	if string(outside.stdout) != firstPrinted[0] {
		t.Errorf("a run outside of the server prints\n%s\nwant\n%s", outside.stdout, firstPrinted[0])
	}
}

// A run that never ends holds up no other run and ends with a stop. Its environment goes on
// with the next run, and one that fails to compile prints its errors.
func TestIntegrationServerRunStop(t *testing.T) {
	address, keys := serverCommandTestStart(t, 1, 2)
	agent := serverCommandTestAgentConnect(t, address, keys[0])
	endless, other := agent.serverCommandTestAgentHostStateCreate(t, 1), agent.serverCommandTestAgentHostStateCreate(t, 1)
	agent.serverCommandTestAgentRunStart(t, endless, serverCommandTestLoopSource)
	agent.serverCommandTestAgentRunWant(t, other, serverCommandTestSource)
	agent.serverCommandTestAgentOutputWant(t, 0, cxabihostserver.CxAbiHostServerCommandStructTypeCodeCxIrRunStop, 0, nil, endless)
	if exitCode, printed := agent.serverCommandTestAgentRunEnd(t, endless); exitCode != valuetypes.CXRuntimeStopped || printed != "" {
		t.Errorf("the stopped run gives exit %d and prints %q", exitCode, printed)
	}
	agent.serverCommandTestAgentRunWant(t, endless, serverCommandTestSource)
	agent.serverCommandTestAgentRunStart(t, other, "package main\n\nfunc main() {\n\tmissing()\n}\n")
	if exitCode, printed := agent.serverCommandTestAgentRunEnd(t, other); exitCode != valuetypes.CXCompilationError || !strings.Contains(printed, "main.cx:4") {
		t.Errorf("the wrong source gives exit %d and prints %q", exitCode, printed)
	}
}

// CX code in the server reads no source file and calls no library that reaches the computer.
func TestIntegrationServerComputerRefused(t *testing.T) {
	address, keys := serverCommandTestStart(t, 1, 1)
	agent := serverCommandTestAgentConnect(t, address, keys[0])
	hostStateGid := agent.serverCommandTestAgentHostStateCreate(t, 1)
	directory := t.TempDir()
	programRunTestProgramWrite(t, directory, "secret.cx", "package secret\n\nfunc Number() (number i32) {\n\tnumber = 4321\n}\n")
	for _, source := range []string{
		"package main\n\nimport \"../../../../../../../../../.." + strings.ReplaceAll(directory, "\\", "/") + "\"\n\nfunc main() {\n\tprintf(\"%d\\n\", secret.Number())\n}\n",
		"package main\n\nimport \"sys/osproc\"\n\nfunc main() {\n\terror, exitCode, output := osproc.CommandExecuteWithJoinedOutput(\"echo 4321\", 100, 1000, \"\")\n\tprintf(\"%s\\n\", output)\n}\n",
		"package main\n\nimport \"sys/net\"\n\nfunc main() {\n\tprintf(\"%d\\n\", net.SocketsSendQueuedBytesAndCollectEvents(1))\n}\n",
	} {
		agent.serverCommandTestAgentRunStart(t, hostStateGid, source)
		if exitCode, printed := agent.serverCommandTestAgentRunEnd(t, hostStateGid); exitCode == valuetypes.CXSuccess || strings.Contains(printed, "4321\n") {
			t.Errorf("exit %d\n%s\nof\n%s", exitCode, printed, source)
		} else {
			t.Logf("exit %d %s", exitCode, printed)
		}
	}
}

// BenchmarkServerCommandRoundTrip is one command of the server over TCP, with its output.
func BenchmarkServerCommandRoundTrip(b *testing.B) {
	address, keys := serverCommandTestStart(b, 1, 1)
	agent := serverCommandTestAgentConnect(b, address, keys[0])
	hostStateGid := agent.serverCommandTestAgentHostStateCreate(b, 1)
	for b.Loop() {
		agent.serverCommandTestAgentOutputWant(b, cxabi.CxAbiCommandStructErrorCodeCxIrRunNotStarted, cxabihostserver.CxAbiHostServerCommandStructTypeCodeCxIrRunStop, 0, nil, hostStateGid)
	}
}

const serverCommandBenchmarkSource = `package main

import "sys/cx_host_abi"

func main() {
	var number i64
	var error i64
	for i := 0; i < 3000000; i++ {
		number, error = cx_host_abi.random_number_generate_i64()
	}
	printf("%d %d\n", number, error)
}
`

// BenchmarkServerRunCommands runs 3000000 commands of CX code, inside of the server and
// with SourceFilesExecuteFon alone.
func BenchmarkServerRunCommands(b *testing.B) {
	b.Run("server", func(b *testing.B) {
		address, keys := serverCommandTestStart(b, 1, 1)
		agent := serverCommandTestAgentConnect(b, address, keys[0])
		hostStateGid := agent.serverCommandTestAgentHostStateCreate(b, 1)
		for b.Loop() {
			agent.serverCommandTestAgentRunWant(b, hostStateGid, serverCommandBenchmarkSource)
		}
	})
	b.Run("alone", func(b *testing.B) {
		for b.Loop() {
			host, _ := cxabihostfilesinmemory.CxAbiHostFilesInMemoryCreateFon(cxabi.CxAbiHostStateMngMakeFof(1), cxabihostfilesinmemory.CxAbiHostFilesInMemoryOptions{})
			var stdout bytes.Buffer
			if code := SourceFilesExecuteFon([]string{"--enable=" + cxAbiHostServerLibraries}, SourceFilesExecuteOptions{SourceFilesExecuteOptionsSourceText: serverCommandBenchmarkSource, SourceFilesExecuteOptionsStdoutWriter: &stdout, SourceFilesExecuteOptionsCxAbiHost: host}); code != valuetypes.CXSuccess {
				b.Fatalf("exit %d %s", code, stdout.String())
			}
		}
	})
}
