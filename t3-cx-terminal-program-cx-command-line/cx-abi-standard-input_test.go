package cx

import (
	"bytes"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	runstate "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-state-outside-memory"
	cxabihostserver "github.com/skycoin/skycoin-cx/t2-cx-operating-system-access-abi-server-for-several-agents"
)

const hostAbiStandardInputSource = `package main

import "sys/cx_host_abi"

func main() {
	global cx_host_abi.byte_buffer_memory
	var bytes [8]ui8
	count, error := cx_host_abi.standard_input_read_bytes_to_command_struct(9L, bytes)
	printf("more than the array holds %d %d\n", count, error)
	count, error = cx_host_abi.standard_input_read_bytes_to_command_struct(-1L, bytes)
	printf("negative %d %d\n", count, error)
	count, error = cx_host_abi.standard_input_read_bytes_to_command_struct(0L, bytes)
	printf("nothing %d %d\n", count, error)
	bytes[3] = 33UB
	count, error = cx_host_abi.standard_input_read_bytes_to_command_struct(3L, bytes)
	printf("array %d %d, %d %d %d %d\n", count, error, bytes[0], bytes[1], bytes[2], bytes[3])
	buffer, address, created := cx_host_abi.byte_buffer_create(16L)
	count, error = cx_host_abi.standard_input_read_bytes_to_byte_buffer(buffer, 14L, 3L)
	printf("outside of the buffer %d %d\n", count, error)
	count, error = cx_host_abi.standard_input_read_bytes_to_byte_buffer(buffer + 1L, 0L, 3L)
	printf("no buffer %d %d\n", count, error)
	count, error = cx_host_abi.standard_input_read_bytes_to_byte_buffer(buffer, 1L, 15L)
	printf("buffer %d %d, %d %d\n", count, error, cx_host_abi.byte_buffer_memory[address], cx_host_abi.byte_buffer_memory[address + 1L])
	count, error = cx_host_abi.standard_input_read_bytes_to_byte_buffer(buffer, 0L, 16L)
	printf("end %d %d\n", count, error)
	count, error = cx_host_abi.standard_input_read_bytes_to_command_struct(8L, bytes)
	printf("end %d %d\n", count, error)
}
`

const hostAbiStandardInputOutput = `more than the array holds 0 2
negative 0 2
nothing 0 0
array 3 0, 97 98 99 33
outside of the buffer 0 2
no buffer 0 5
buffer 4 0, 0 100
end 0 0
end 0 0
`

// hostAbiStandardInputRun runs program with stdin and the library cx-host-abi.
func hostAbiStandardInputRun(t *testing.T, stdin io.Reader, host cxabi.CxAbiHost, program string, arguments ...string) (string, int) {
	t.Helper()
	var output bytes.Buffer
	code := SourceFilesExecuteFon(append(append([]string{"--enable=cx-host-abi"}, arguments...), program), SourceFilesExecuteOptions{
		SourceFilesExecuteOptionsStdinReader:  stdin,
		SourceFilesExecuteOptionsStdoutWriter: &output,
		SourceFilesExecuteOptionsStderrWriter: &output,
		SourceFilesExecuteOptionsCxAbiHost:    host,
	})
	return output.String(), code
}

// Both loops, the host in memory and a replay without the input print the same.
func TestIntegrationHostAbiStandardInput(t *testing.T) {
	program := hostAbiProgramWrite(t, hostAbiStandardInputSource)
	for _, executor := range []string{"old", "vm"} {
		record := filepath.Join(t.TempDir(), "run.cxabi")
		memoryHost, created := cxabihostserver.CxAbiHostFilesInMemoryCreateFon(cxabi.CxAbiHostStateMngMake(1), cxabihostserver.CxAbiHostFilesInMemoryOptions{CxAbiHostFilesInMemoryOptionsStandardInputReader: strings.NewReader("abcdefg")})
		if !created {
			t.Fatal("no free state")
		}
		for _, run := range []struct {
			name      string
			stdin     io.Reader
			host      cxabi.CxAbiHost
			arguments []string
		}{
			{"live", strings.NewReader("abcdefg"), nil, nil},
			{"output file", strings.NewReader("abcdefg"), nil, []string{"--host-abi-record=" + record}},
			{"replay", nil, nil, []string{"--host-abi-replay=" + record}},
			{"in memory", nil, memoryHost, nil},
		} {
			if output, code := hostAbiStandardInputRun(t, run.stdin, run.host, program, append(run.arguments, "--executor="+executor)...); output != hostAbiStandardInputOutput || code != valuetypes.CXSuccess {
				t.Errorf("%s %s: exit %d\n%s", executor, run.name, code, output)
			}
		}
	}
}

// A command and os.StandardInputReadLine read one stream, and no byte is lost between them.
func TestIntegrationHostAbiStandardInputWithLineRead(t *testing.T) {
	program := hostAbiProgramWrite(t, `package main

import "sys/cx_host_abi"
import "sys/os"

func main() {
	var bytes [2]ui8
	var line [16]ui8
	printf("%d", os.StandardInputReadLine(line))
	count, error := cx_host_abi.standard_input_read_bytes_to_command_struct(2L, bytes)
	printf(" %d %d %d %d", count, error, bytes[0], bytes[1])
	printf(" %d", os.StandardInputReadLine(line))
	printf(" %d\n", line[0])
}
`)
	for _, executor := range []string{"old", "vm"} {
		if output, code := hostAbiStandardInputRun(t, strings.NewReader("first\nsecond\n"), nil, program, "--executor="+executor); output != "5 2 0 115 101 4 99\n" || code != valuetypes.CXSuccess {
			t.Errorf("%s: exit %d %q", executor, code, output)
		}
	}
}

// An input that fails gives the bytes before the failure and then the error 26. A slice works
// like an array, on the old loop.
func TestIntegrationHostAbiStandardInputReadFailed(t *testing.T) {
	const source = `package main

import "sys/cx_host_abi"

func main() {
	DECLARATION
	count, error := cx_host_abi.standard_input_read_bytes_to_command_struct(4L, bytes)
	printf("%d %d", count, error)
	count, error = cx_host_abi.standard_input_read_bytes_to_command_struct(4L, bytes)
	printf(" %d %d %d\n", count, error, bytes[0])
}
`
	for _, declaration := range []string{"var bytes [4]ui8", "var bytes []ui8\n\tbytes = resize(bytes, 4)"} {
		program := hostAbiProgramWrite(t, strings.Replace(source, "DECLARATION", declaration, 1))
		for _, executor := range []string{"old", "auto"} {
			stdin := io.MultiReader(strings.NewReader("ab"), iotest.ErrReader(errors.New("no input")))
			if output, code := hostAbiStandardInputRun(t, stdin, nil, program, "--executor="+executor); output != "2 0 0 26 97\n" || code != valuetypes.CXSuccess {
				t.Errorf("%s %s: exit %d %q", executor, declaration, code, output)
			}
		}
	}
}

// The commands belong to the library terminal. A prompt is written before the command waits,
// and the run is in the state of a wait for input.
func TestIntegrationHostAbiStandardInputWait(t *testing.T) {
	program := hostAbiProgramWrite(t, `package main

import "sys/cx_host_abi"

func main() {
	var bytes [4]ui8
	printf("prompt")
	count, error := cx_host_abi.standard_input_read_bytes_to_command_struct(4L, bytes)
	printf("%d %d\n", count, error)
}
`)
	for _, executor := range []string{"old", "vm"} {
		stdin, stdinWriter := io.Pipe()
		stdoutReader, stdout := io.Pipe()
		var reader SourceFilesExecuteStateReader
		ended := make(chan int, 1)
		go func() {
			ended <- SourceFilesExecuteFon([]string{"--executor=" + executor, "--enable=cx-host-abi", program}, SourceFilesExecuteOptions{
				SourceFilesExecuteOptionsStdinReader:  stdin,
				SourceFilesExecuteOptionsStdoutWriter: stdout,
				SourceFilesExecuteOptionsStateReader:  &reader,
			})
			if err := stdout.Close(); err != nil {
				t.Error(err)
			}
		}()
		prompt := make([]byte, len("prompt"))
		if _, err := io.ReadFull(stdoutReader, prompt); err != nil || string(prompt) != "prompt" {
			t.Fatalf("%s: %q, %v", executor, prompt, err)
		}
		programRunStateWait(t, &reader, runstate.CxRunStateCodeInputWait)
		if _, err := stdinWriter.Write([]byte("ab")); err != nil {
			t.Fatal(err)
		}
		rest, err := io.ReadAll(stdoutReader)
		if code := <-ended; err != nil || code != valuetypes.CXSuccess || string(rest) != "2 0\n" {
			t.Errorf("%s: exit %d %q, %v", executor, code, rest, err)
		}
	}
	if output, code := hostAbiStandardInputRun(t, nil, nil, program, "--disable=terminal"); code != valuetypes.CXRuntimeLibraryDisabled || !strings.Contains(output, "library terminal is not enabled") {
		t.Errorf("without the library: exit %d %q", code, output)
	}
}
