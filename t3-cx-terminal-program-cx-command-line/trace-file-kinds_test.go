//go:build !nocxos

package cx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const traceFileKindsSource = `package main

import "sys/os"
import "sys/string"
import "sys/cx_host_abi"

func main() {
	var file i32 = os.FileCreate("out.txt")
	var done bool = os.FileDescriptorWriteUi8Slice(file, string.ConvertStringToBytes("text\n"))
	var position i64 = os.FileDescriptorSetOffset(file, 0L, 0)
	done = os.FileDescriptorSyncWrittenBytesToDisk(file)
	done = os.FileDescriptorClose(file)
	text, found := os.FileReadAllText("out.txt")
	path, pathError := cx_host_abi.string_create("out.txt")
	descriptor, openError := cx_host_abi.os_file_open_with_read_write_access(path)
	var bytes [4]ui8
	countWritten, writeError := cx_host_abi.os_file_descriptor_write_bytes_from_command_struct(descriptor, 0L, 4L, bytes)
	countRead, readError := cx_host_abi.os_file_descriptor_read_bytes_to_command_struct(descriptor, 0L, 4L, bytes)
	closeError := cx_host_abi.os_file_descriptor_close(descriptor)
	done = os.FileRemove("out.txt")
	done = os.DirectoryCreateWithParents("tree/leaf")
	names, listed := os.DirectoryReadEntryNames("tree")
	done = os.DirectoryRemoveWithContents("tree")
	var directory str = os.WorkingDirectoryReadPath()
}
`

// A traced run names each file command by its kind, one line per command
// in the order the program runs them, for every file kind of
// docs/Sandbox.md section 2.
func TestIntegrationTraceNamesEveryFileKind(t *testing.T) {
	directory := t.TempDir()
	program := filepath.Join(directory, "kinds.cx")
	if err := os.WriteFile(program, []byte(traceFileKindsSource), 0o644); err != nil {
		t.Fatal(err)
	}
	tracePath := filepath.Join(directory, "trace.txt")
	command := exec.Command(os.Args[0], "--enable=file,cx-host-abi", "--sandbox", directory, "--trace", tracePath, program)
	command.Dir = directory
	command.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("cx: %v\n%s", err, output)
	}
	content, err := os.ReadFile(tracePath)
	if err != nil {
		t.Fatal(err)
	}
	var kinds []string
	for _, line := range strings.Split(strings.TrimSuffix(string(content), "\n"), "\n")[1:] {
		if fields := strings.Split(line, "\t"); len(fields) > 4 && fields[0] == "file" {
			kinds = append(kinds, fields[4])
		}
	}
	want := "FileOpen FileWrite FileSeek FileSync FileClose FileRead FileOpen FileClose FileOpen FileWriteAtOffset FileReadAtOffset FileClose FileRemove DirectoryTreeCreate DirectoryEntriesRead DirectoryTreeRemove WorkingDirectoryRead"
	if got := strings.Join(kinds, " "); got != want {
		t.Errorf("trace kinds\n%s\nwant\n%s\ntrace:\n%s", got, want, content)
	}
}
