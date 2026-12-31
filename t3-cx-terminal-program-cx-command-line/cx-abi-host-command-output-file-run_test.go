package cx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// A replay prints what the run that wrote the file printed, on either loop, and leaves its
// empty sandbox empty.
func TestIntegrationHostAbiReplayEqual(t *testing.T) {
	for _, name := range []string{"test-host-abi-file.cx", "test-host-abi-file-directory.cx", "test-host-abi-file-bytes.cx"} {
		t.Run(name, func(t *testing.T) { hostAbiReplayEqualCheck(t, name) })
	}
}

func hostAbiReplayEqualCheck(t *testing.T, name string) {
	t.Helper()
	path, err := filepath.Abs(testsProgramPathText(name))
	if err != nil {
		t.Fatal(err)
	}
	var outputFiles [2]string
	for index, executor := range []string{"old", "vm"} {
		outputFilePath := filepath.Join(t.TempDir(), "run.cxabi")
		firstRun, code := hostAbiFileRun(t, t.TempDir(), path, "--enable=file,cx-host-abi", "--executor="+executor, "--host-abi-record="+outputFilePath)
		if code != valuetypes.CXSuccess {
			t.Fatalf("%s: exit %d\n%s", executor, code, firstRun)
		}
		outputFile, err := os.ReadFile(outputFilePath)
		if err != nil {
			t.Fatal(err)
		}
		outputFiles[index] = string(outputFile)
		for _, replayExecutor := range []string{"old", "vm"} {
			sandbox := t.TempDir()
			replayed, code := hostAbiFileRun(t, sandbox, path, "--enable=file,cx-host-abi", "--executor="+replayExecutor, "--host-abi-replay="+outputFilePath)
			if replayed != firstRun || code != valuetypes.CXSuccess {
				t.Errorf("first run on %s, replayed on %s: exit %d and\n%s", executor, replayExecutor, code, replayed)
			}
			if entries, err := os.ReadDir(sandbox); err != nil || len(entries) != 0 {
				t.Errorf("the replay left %d files, %v", len(entries), err)
			}
		}
	}
	if outputFiles[0] != outputFiles[1] {
		t.Error("the loops write different output files of one run")
	}
}

// The program copies the first byte of in.txt and the count its argument names,
// and ends with os.ProgramExitWithCode.
const hostAbiReplaySource = `package main

import "sys/cx_host_abi"
import "sys/os"

func main() {
	global cx_host_abi.byte_buffer_memory
	path, stored := cx_host_abi.string_create("in.txt")
	file, opened := cx_host_abi.os_file_open_with_read_access(path)
	buffer, address, created := cx_host_abi.byte_buffer_create(8L)
	count, error := cx_host_abi.os_file_descriptor_read_bytes_to_byte_buffer(file, 0L, buffer, 0L, BYTECOUNT)
	printf("%d %d %d\n", count, error, cx_host_abi.byte_buffer_memory[address])
	os.ProgramExitWithCode(3)
}
`

func TestIntegrationHostAbiReplayDiffers(t *testing.T) {
	dir := t.TempDir()
	outputFilePath, input := filepath.Join(dir, "run.cxabi"), filepath.Join(dir, "in.txt")
	fileWrite := func(path string, content string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	program, other := filepath.Join(dir, "p.cx"), filepath.Join(dir, "other.cx")
	fileWrite(program, strings.ReplaceAll(hostAbiReplaySource, "BYTECOUNT", "2L"))
	fileWrite(other, strings.ReplaceAll(hostAbiReplaySource, "BYTECOUNT", "3L"))
	for _, executor := range []string{"old", "vm"} {
		fileWrite(input, "AB")
		arguments := []string{"--enable=file,cx-host-abi", "--executor=" + executor}
		out, code := hostAbiFileRun(t, dir, program, append(arguments, "--host-abi-record="+outputFilePath)...)
		if out != "2 0 65\n" || code != 3 {
			t.Fatalf("%s: exit %d\n%s", executor, code, out)
		}
		// The replay reads the old bytes from the output file, not the new file.
		fileWrite(input, "ZZ")
		replay := append(arguments, "--host-abi-replay="+outputFilePath)
		if out, code = hostAbiFileRun(t, dir, program, replay...); out != "2 0 65\n" || code != 3 {
			t.Errorf("%s: replay exit %d\n%s", executor, code, out)
		}
		out, code = hostAbiFileRun(t, dir, other, replay...)
		if code != valuetypes.CXRuntimeError || !strings.Contains(out, "command 4, os-file-descriptor_read-bytes-to-byte-buffer, has other inputs than the output file") {
			t.Errorf("%s: replay of another program exit %d\n%s", executor, code, out)
		}
	}
	outputFile, err := os.ReadFile(outputFilePath)
	if err != nil {
		t.Fatal(err)
	}
	fileWrite(outputFilePath, string(outputFile[:len(outputFile)-1]))
	for _, refused := range []struct{ argument, want string }{
		{"--host-abi-replay=" + outputFilePath, "the end of the output file is damaged"},
		{"--host-abi-replay=" + input, "not a command output file"},
		{"--host-abi-replay=" + filepath.Join(dir, "missing"), "--host-abi-replay: "},
	} {
		if out, code := hostAbiFileRun(t, dir, program, "--enable=file,cx-host-abi", refused.argument); code != valuetypes.CXCompilationError || !strings.Contains(out, refused.want) {
			t.Errorf("%s: exit %d\n%s", refused.argument, code, out)
		}
	}
	if out, code := hostAbiFileRun(t, dir, program, "--host-abi-record=a", "--host-abi-replay=b"); code != valuetypes.CXCompilationError || !strings.Contains(out, "cannot both be given") {
		t.Errorf("both flags: exit %d\n%s", code, out)
	}
}

// A program that vm refuses runs no command, so it leaves no output file and keeps an older one.
func TestIntegrationHostAbiRecordOfRefusedProgram(t *testing.T) {
	dir := t.TempDir()
	program, outputFilePath := filepath.Join(dir, "p.cx"), filepath.Join(dir, "run.cxabi")
	// vm takes no element of a slice of slices as the bytes of a command.
	source := `package main

import "sys/cx_host_abi"

func main() {
	var rows [][]ui8
	row := []ui8{1UB}
	rows = append(rows, row)
	buffer, address, created := cx_host_abi.byte_buffer_create(8L)
	written := cx_host_abi.byte_buffer_write_bytes_from_command_struct(buffer, 0L, 1L, rows[0])
}
`
	if err := os.WriteFile(program, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	arguments := []string{"--enable=cx-host-abi", "--executor=vm", "--host-abi-record=" + outputFilePath}
	out, code := hostAbiFileRun(t, dir, program, arguments...)
	if code != valuetypes.CXRuntimeNotImplemented || !strings.Contains(out, "cannot run on vm") {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if _, err := os.Stat(outputFilePath); !os.IsNotExist(err) {
		t.Errorf("the refused program left an output file, %v", err)
	}
	if err := os.WriteFile(outputFilePath, []byte("older"), 0o600); err != nil {
		t.Fatal(err)
	}
	hostAbiFileRun(t, dir, program, arguments...)
	if older, err := os.ReadFile(outputFilePath); string(older) != "older" {
		t.Errorf("the refused program changed the older output file to %q, %v", older, err)
	}
	missing := "--host-abi-record=" + filepath.Join(dir, "missing", "run.cxabi")
	if out, code := hostAbiFileRun(t, dir, program, "--enable=cx-host-abi", "--executor=old", missing); code != valuetypes.CXCompilationError || !strings.Contains(out, "--host-abi-record: ") {
		t.Errorf("an output file in a missing directory: exit %d\n%s", code, out)
	}
}
