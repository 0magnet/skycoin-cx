package cx

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	cxabihostserver "github.com/skycoin/skycoin-cx/t2-cx-operating-system-access-abi-server-for-several-agents"
)

// sandboxMemoryTestRun runs the program at path on a new host of options, which
// also gives sys/os its files. No file of the computer is made in directory.
func sandboxMemoryTestRun(t *testing.T, options cxabihostserver.CxAbiHostFilesInMemoryOptions, directory string, path string, arguments ...string) executionRecordRun {
	t.Helper()
	if options.CxAbiHostFilesInMemoryOptionsFileSystem == nil {
		options.CxAbiHostFilesInMemoryOptionsFileSystem = sandbox.FileSystemMemoryMake()
	}
	host, created := cxabihostserver.CxAbiHostFilesInMemoryCreateFon(cxabi.CxAbiHostStateMngMake(1), options)
	if !created {
		t.Fatal("no free state")
	}
	return sandboxMemoryHostTestRun(t, host, options.CxAbiHostFilesInMemoryOptionsFileSystem, directory, path, arguments...)
}

// sandboxMemoryHostTestRun runs the program at path on host, whose files are fileSystem.
func sandboxMemoryHostTestRun(t *testing.T, host *cxabihostserver.CxAbiHostFilesInMemory, fileSystem *sandbox.FileSystemMemory, directory string, path string, arguments ...string) executionRecordRun {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := SourceFilesExecuteFon(append(append([]string{"--sandbox=" + directory}, arguments...), path), SourceFilesExecuteOptions{
		SourceFilesExecuteOptionsStdoutWriter: &stdout,
		SourceFilesExecuteOptionsStderrWriter: &stderr,
		SourceFilesExecuteOptionsFileSystem:   fileSystem,
		SourceFilesExecuteOptionsCxAbiHost:    host,
	})
	if entries, err := os.ReadDir(directory); err != nil || len(entries) != 0 {
		t.Errorf("the run left %d files in the directory, %v", len(entries), err)
	}
	return executionRecordRun{stdout: stdout.Bytes(), stderr: stderr.Bytes(), exitCode: code}
}

// hostAbiTargetSandboxMemoryRun runs program on the host in memory, where both
// loops must print the same.
func hostAbiTargetSandboxMemoryRun(t *testing.T, directory string, program hostAbiTargetProgram) executionRecordRun {
	var runs [2]executionRecordRun
	for index, executor := range []string{"old", "vm"} {
		runs[index] = sandboxMemoryTestRun(t, cxabihostserver.CxAbiHostFilesInMemoryOptions{}, directory, program.hostAbiTargetProgramPath, "--executor="+executor, "--enable="+program.hostAbiTargetProgramLibraries)
	}
	if fmt.Sprint(runs[0]) != fmt.Sprint(runs[1]) {
		t.Errorf("the old loop gives exit %d and\n%s\nvm exit %d and\n%s", runs[0].exitCode, runs[0].stdout, runs[1].exitCode, runs[1].stdout)
	}
	return runs[1]
}

const sandboxMemoryDeterministicSource = `package main

import "sys/cx_host_abi"
import "sys/time"

func main() {
	var monotonic i64
	var wall i64
	var number i64
	var error i64
	for i := 0; i < 3; i++ {
		monotonic, error = cx_host_abi.clock_monotonic_read_nanoseconds()
		wall, error = cx_host_abi.clock_wall_read_nanoseconds()
		number, error = cx_host_abi.random_number_generate_i64()
		printf("%d %d %d\n", monotonic, wall, number)
		error = cx_host_abi.clock_monotonic_wait_nanoseconds(3600000000000L)
	}
	time.ClockMonotonicWaitMilliseconds(1000)
	printf("%d %d\n", time.ClockWallReadNanosecondsSince1970(), i64.rand(0L, 1000000L))
	path, error1 := cx_host_abi.string_create("a.txt")
	file, error2 := cx_host_abi.os_file_create(path)
	buffer, address, error3 := cx_host_abi.byte_buffer_create(8L)
	count, error4 := cx_host_abi.os_file_descriptor_write_bytes_from_byte_buffer(file, 0L, buffer, 0L, 8L)
	printf("%d %d %d %d %d %d\n", path, file, buffer, address, count, error1 + error2 + error3 + error4)
}
`

// Runs with equal options print the same and make the same output file, byte for
// byte, on both loops. The clocks start where the options say and move by one
// step for each reading and by the waits. An hour does not pass.
func TestIntegrationSandboxMemoryDeterministic(t *testing.T) {
	program := hostAbiProgramWrite(t, sandboxMemoryDeterministicSource)
	options := cxabihostserver.CxAbiHostFilesInMemoryOptions{CxAbiHostFilesInMemoryOptionsClockWallStartNanoseconds: 1700000000000000000, CxAbiHostFilesInMemoryOptionsClockReadStepNanoseconds: 7}
	run := func(options cxabihostserver.CxAbiHostFilesInMemoryOptions, executor string) (string, string) {
		t.Helper()
		outputFilePath := filepath.Join(t.TempDir(), "run.cxabi")
		result := sandboxMemoryTestRun(t, options, t.TempDir(), program, "--executor="+executor, "--enable="+hostAbiTargetLibraries, "--host-abi-record="+outputFilePath)
		outputFile, err := os.ReadFile(outputFilePath)
		if err != nil || result.exitCode != valuetypes.CXSuccess {
			t.Fatalf("%s: exit %d, %v\n%s%s", executor, result.exitCode, err, result.stdout, result.stderr)
		}
		return string(result.stdout), string(outputFile)
	}
	output, outputFile := run(options, "old")
	for _, executor := range []string{"old", "vm", "vm"} {
		if again, outputFileAgain := run(options, executor); again != output || outputFileAgain != outputFile {
			t.Errorf("%s gives\n%s\nwant\n%s\nthe output files are equal: %t", executor, again, output, outputFileAgain == outputFile)
		}
	}
	lines := strings.Split(output, "\n")
	for index, want := range []string{"0 1700000000000000007 ", "3600000000014 1700003600000000021 ", "7200000000028 1700007200000000035 "} {
		if !strings.HasPrefix(lines[index], want) {
			t.Errorf("line %d is %q, want %q", index, lines[index], want)
		}
	}
	options.CxAbiHostFilesInMemoryOptionsRandomSeed[0] = 1
	if other, _ := run(options, "vm"); other == output {
		t.Error("another seed gives the same numbers")
	}
}

const sandboxMemoryLimitsSource = `package main

import "sys/cx_host_abi"
import "sys/string"

func main() {
	var error i64
	var path i64
	var files [4]i64
	for i := 0; i < 4; i++ {
		path, error = cx_host_abi.string_create(string.Concatenate("file", i32.str(i)))
		files[i], error = cx_host_abi.os_file_create(path)
		printf("create %d: error %d, no file %v\n", i, error, files[i] == 0L)
	}
	buffer, address, error1 := cx_host_abi.byte_buffer_create(8192L)
	count, error2 := cx_host_abi.os_file_descriptor_write_bytes_from_byte_buffer(files[0], 0L, buffer, 0L, 6000L)
	printf("write %d, error %d\n", count, error2)
	count, error2 = cx_host_abi.os_file_descriptor_write_bytes_from_byte_buffer(files[1], 0L, buffer, 0L, 4001L)
	printf("write %d, error %d\n", count, error2)
	count, error2 = cx_host_abi.os_file_descriptor_write_bytes_from_byte_buffer(files[1], 4611686018427387904L, buffer, 0L, 1L)
	printf("write %d, error %d\n", count, error2)
	size, error3 := cx_host_abi.os_file_descriptor_read_file_byte_count(files[1])
	printf("size %d, error %d\n", size, error3)
	count, error2 = cx_host_abi.os_file_descriptor_write_bytes_from_byte_buffer(files[1], 0L, buffer, 0L, 4000L)
	printf("write %d, error %d\n", count, error2)
}
`

// A command over a limit gives an error and the run goes on. A write takes the bytes that
// fit and returns their count, as TestIntegrationHostAbiFileDiskFull wants it of the disk.
func TestIntegrationSandboxMemoryLimits(t *testing.T) {
	program := hostAbiProgramWrite(t, sandboxMemoryLimitsSource)
	const want = "create 0: error 0, no file false\ncreate 1: error 0, no file false\ncreate 2: error 0, no file false\ncreate 3: error 1011, no file true\n" +
		"write 6000, error 0\nwrite 4000, error 1012\nwrite 0, error 1012\nsize 4000, error 0\nwrite 4000, error 0\n"
	for _, executor := range []string{"old", "vm"} {
		options := cxabihostserver.CxAbiHostFilesInMemoryOptions{CxAbiHostFilesInMemoryOptionsFileCountMaximum: 3, CxAbiHostFilesInMemoryOptionsFileByteCountMaximum: 10000}
		if run := sandboxMemoryTestRun(t, options, t.TempDir(), program, "--executor="+executor, "--enable="+hostAbiTargetLibraries); run.exitCode != valuetypes.CXSuccess || string(run.stdout) != want {
			t.Errorf("%s: exit %d\n%s%s", executor, run.exitCode, run.stdout, run.stderr)
		}
	}
}

// sandboxMemorySeparateSource writes its number to a file with the name every
// such program uses and reads it back, 200 times.
const sandboxMemorySeparateSource = `package main

import "sys/cx_host_abi"
import "sys/os"

func main() {
	global cx_host_abi.byte_buffer_memory
	var file i64
	var count i64
	var error i64
	var errors i64
	other, error1 := cx_host_abi.string_create("other-OTHER")
	missing, error2 := cx_host_abi.os_file_open_with_read_access(other)
	path, error3 := cx_host_abi.string_create("same")
	own, error4 := cx_host_abi.string_create("other-NUMBER")
	buffer, address, error5 := cx_host_abi.byte_buffer_create(1L)
	number, error6 := cx_host_abi.random_number_generate_i64()
	printf("errors %d %d %d %d %d, number %d\n", error1, error2, error3, error4, error5 + error6, number)
	file, error = cx_host_abi.os_file_create(own)
	errors = error
	for i := 0; i < 200; i++ {
		cx_host_abi.byte_buffer_memory[address] = NUMBERUB
		file, error = cx_host_abi.os_file_create(path)
		errors = errors + error
		count, error = cx_host_abi.os_file_descriptor_write_bytes_from_byte_buffer(file, 0L, buffer, 0L, 1L)
		errors = errors + error + cx_host_abi.os_file_descriptor_close(file)
		cx_host_abi.byte_buffer_memory[address] = 0UB
		file, error = cx_host_abi.os_file_open_with_read_access(path)
		errors = errors + error
		count, error = cx_host_abi.os_file_descriptor_read_bytes_to_byte_buffer(file, 0L, buffer, 0L, 1L)
		errors = errors + error + cx_host_abi.os_file_descriptor_close(file)
		test(cx_host_abi.byte_buffer_memory[address], NUMBERUB, "the byte of another program")
	}
	printf("errors %d, sys/os has the file %v\n", errors, os.FileOpenWithReadAccess("same") >= 0)
}
`

// Two programs that run at once, each in its own state of one manager, never see
// a file, string or buffer of the other. Their equal seeds give equal output.
func TestIntegrationSandboxMemorySeparate(t *testing.T) {
	const want = "errors 0 1001 0 0 0, number -6013934507156142119\nerrors 0, sys/os has the file true\n"
	var fileSystems [2]*sandbox.FileSystemMemory
	ended := make(chan executionRecordRun, len(fileSystems))
	states := cxabi.CxAbiHostStateMngMake(len(fileSystems))
	for index := range fileSystems {
		fileSystems[index] = sandbox.FileSystemMemoryMake()
		source := strings.NewReplacer("NUMBER", strconv.Itoa(index+1), "OTHER", strconv.Itoa(2-index)).Replace(sandboxMemorySeparateSource)
		host, created := cxabihostserver.CxAbiHostFilesInMemoryCreateFon(states, cxabihostserver.CxAbiHostFilesInMemoryOptions{CxAbiHostFilesInMemoryOptionsFileSystem: fileSystems[index]})
		if !created {
			t.Fatal("no free state")
		}
		program, directory := hostAbiProgramWrite(t, source), t.TempDir()
		go func() {
			ended <- sandboxMemoryHostTestRun(t, host, fileSystems[index], directory, program, "--enable="+hostAbiTargetLibraries)
		}()
	}
	for range fileSystems {
		if run := <-ended; run.exitCode != valuetypes.CXSuccess || string(run.stdout) != want {
			t.Errorf("exit %d\n%s%s", run.exitCode, run.stdout, run.stderr)
		}
	}
	for index, fileSystem := range fileSystems {
		files := map[string]string{}
		fileSystem.FileSystemMemoryEntriesVisit(func(programPath sandbox.FileSystemPathText, directory bool, content []byte) {
			files[string(programPath)] = string(content)
		})
		if own := "other-" + strconv.Itoa(index+1); len(files) != 2 || files["same"] != string(rune(index+1)) || files[own] != "" {
			t.Errorf("program %d leaves %q", index+1, files)
		}
	}
}
