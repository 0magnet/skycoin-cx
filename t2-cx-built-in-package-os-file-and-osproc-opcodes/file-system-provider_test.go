package fileopcodes

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-runtime-commands-program-sends-to-host"
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"
	hostpath "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-validated-host-paths"
	sandboxfiles "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t2-cx-operating-system-access-file-system-on-disk-or-in-browser"
	fileprovider "github.com/skycoin/skycoin-cx/t1-cx-runtime-file-command-executor"
)

var fileCommandsGoldenWrite = flag.Bool("golden-write", false, "write testdata/file-commands.txt instead of comparing")

// fileScriptResourceNone marks a step that names no handle.
const fileScriptResourceNone = -1

// fileScriptSteps is a run of every file kind, its failures included.
func fileScriptSteps() []fileScriptStep {
	none := fileScriptResourceNone
	length := binary.LittleEndian.AppendUint64(nil, 7)
	return []fileScriptStep{
		{hostcommand.HostCommandDirectoryTreeCreateMakeFof([]byte("d/e")), none},
		{hostcommand.HostCommandFileOpenMakeFof([]byte("d/a.bin"), hostcommand.HostCommandFileOpenModeCreate), none},
		{hostcommand.HostCommandFileWriteMakeFof(0, []byte("hello\r\nworld")), 1},
		{hostcommand.HostCommandFileWriteMakeFof(0, length), 1},
		{hostcommand.HostCommandFileSyncMakeFof(0), 1},
		{hostcommand.HostCommandFileSeekMakeFof(0, 0, io.SeekStart), 1},
		{hostcommand.HostCommandFileReadMakeFof(0, 5), 1},
		{hostcommand.HostCommandFileSeekMakeFof(0, -1, io.SeekStart), 1},
		{hostcommand.HostCommandFileSeekMakeFof(0, -8, io.SeekEnd), 1},
		{hostcommand.HostCommandFileReadMakeFof(0, 8), 1},
		{hostcommand.HostCommandFileReadMakeFof(0, 1), 1},
		{hostcommand.HostCommandFileReadMakeFof(0, -1), 1},
		{hostcommand.HostCommandFileCloseMakeFof(0), 1},
		{hostcommand.HostCommandFileCloseMakeFof(0), 1},
		{hostcommand.HostCommandFileReadMakeFof(0, 1), 1},
		{hostcommand.HostCommandFileWriteMakeFof(0, []byte("x")), 1},
		{hostcommand.HostCommandFileSeekMakeFof(0, 0, io.SeekStart), 1},
		{hostcommand.HostCommandFileSyncMakeFof(0), 1},
		{hostcommand.HostCommandFileOpenMakeFof([]byte("d/a.bin"), hostcommand.HostCommandFileOpenModeRead), none},
		{hostcommand.HostCommandFileWriteMakeFof(0, []byte("x")), 18},
		{hostcommand.HostCommandFileCloseMakeFof(0), 18},
		{hostcommand.HostCommandFileOpenMakeFof([]byte("d/./a.bin"), hostcommand.HostCommandFileOpenModeReadWrite), none},
		{hostcommand.HostCommandFileSeekMakeFof(0, 0, io.SeekEnd), 21},
		{hostcommand.HostCommandFileCloseMakeFof(0), 21},
		{hostcommand.HostCommandFileReadWholeMakeFof([]byte("d/a.bin")), none},
		{hostcommand.HostCommandDirectoryEntriesReadMakeFof([]byte("d")), none},
		{hostcommand.HostCommandDirectoryEntriesReadMakeFof([]byte("d/a.bin")), none},
		{hostcommand.HostCommandFileOpenMakeFof([]byte("missing"), hostcommand.HostCommandFileOpenModeRead), none},
		{hostcommand.HostCommandFileOpenMakeFof([]byte("../escape"), hostcommand.HostCommandFileOpenModeRead), none},
		{hostcommand.HostCommandFileOpenMakeFof([]byte("/absolute"), hostcommand.HostCommandFileOpenModeCreate), none},
		{hostcommand.HostCommandFileOpenMakeFof([]byte("d/a.bin"), 9), none},
		{hostcommand.HostCommandFileRemoveMakeFof([]byte("d")), none},
		{hostcommand.HostCommandDirectoryTreeRemoveMakeFof([]byte("d")), none},
		{hostcommand.HostCommandDirectoryTreeRemoveMakeFof([]byte(".")), none},
		{hostcommand.HostCommandDirectoryTreeRemoveMakeFof([]byte("d")), none},
		{hostcommand.HostCommandFileRemoveMakeFof([]byte("d")), none},
		{hostcommand.HostCommandWorkingDirectoryReadMakeFof(), none},
		{hostcommand.HostCommand{HostCommandTypeCode: hostcommand.HostCommandTypeCodeNetSocketEventBatchUpdate}, none},
		{hostcommand.HostCommandFileOpenMakeFof([]byte("offset"), hostcommand.HostCommandFileOpenModeCreate), none},
		{hostcommand.HostCommandFileWriteMakeFof(0, []byte("ab")), 38},
		{hostcommand.HostCommandFileWriteAtOffsetMakeFof(0, 4, []byte("ef")), 38},
		{hostcommand.HostCommandFileReadAtOffsetMakeFof(0, 0, make([]byte, 6)), 38},
		{hostcommand.HostCommandFileReadAtOffsetMakeFof(0, 5, make([]byte, 6)), 38},
		{hostcommand.HostCommandFileReadAtOffsetMakeFof(0, 6, make([]byte, 6)), 38},
		{hostcommand.HostCommandFileReadAtOffsetMakeFof(0, -1, make([]byte, 6)), 38},
		{hostcommand.HostCommandFileWriteAtOffsetMakeFof(0, -1, []byte("x")), 38},
		{hostcommand.HostCommandFileSeekMakeFof(0, 0, io.SeekCurrent), 38},
		{hostcommand.HostCommandFileCloseMakeFof(0), 38},
		{hostcommand.HostCommandFileWriteAtOffsetMakeFof(0, 0, []byte("x")), 38},
	}
}

// fileScriptRun runs the script on provider and closes what it left open.
func fileScriptRun(t *testing.T, provider hostcommand.HostCommandExecutor) []fileScriptEntry {
	t.Helper()
	steps := fileScriptSteps()
	resources := make([]int64, len(steps))
	entries := make([]fileScriptEntry, len(steps))
	for index, step := range steps {
		command := step.fileScriptStepCommand
		if step.fileScriptStepResource != fileScriptResourceNone {
			command.HostCommandResource = resources[step.fileScriptStepResource]
		}
		var result hostcommand.HostCommandResult
		provider.HostCommandExecutorCommandExecuteFon(&command, &result)
		resources[index] = result.HostCommandResultResource
		result.HostCommandResultBytes = bytes.Clone(result.HostCommandResultBytes)
		if step.fileScriptStepResource != fileScriptResourceNone {
			command.HostCommandResource = int64(step.fileScriptStepResource)
		}
		if command.HostCommandTypeCode == hostcommand.HostCommandTypeCodeFileOpen && result.HostCommandResultCode == 0 {
			result.HostCommandResultResource = int64(index)
		}
		entries[index] = fileScriptEntry{command, result}
	}
	return entries
}

// fileScriptTranscript is what a program sees of entries: whether each
// command worked and what it gave, without the failure codes, which follow
// the host (Windows reports listing a file as not found), and without the
// working directory, which is a host path on the OS backing.
func fileScriptTranscript(entries []fileScriptEntry) string {
	var out strings.Builder
	for _, entry := range entries {
		result := &entry.fileScriptEntryResult
		content := result.HostCommandResultBytes
		if entry.fileScriptEntryCommand.HostCommandTypeCode == hostcommand.HostCommandTypeCodeWorkingDirectoryRead {
			content = nil
		}
		fmt.Fprintf(&out, "%s worked=%v resource=%d integers=%v bytes=%q\n", hostcommand.HostCommandTypeNameReadFof(entry.fileScriptEntryCommand.HostCommandTypeCode), result.HostCommandResultCode == 0, result.HostCommandResultResource, result.HostCommandResultIntegers, content)
	}
	return out.String()
}

func fileProviderOsMake(t *testing.T) *fileprovider.HostCommandFileExecutor {
	t.Helper()
	sandboxRoot, err := hostpath.SandboxRootNew(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fileSystem, fileError := sandboxfiles.FileSystemOsOpen(sandboxRoot)
	if fileError != nil {
		t.Fatal(fileError.FileErrorTextOf(nil))
	}
	t.Cleanup(func() {
		if err := sandboxfiles.FileSystemClose(fileSystem); err != nil {
			t.Error(err)
		}
	})
	return fileprovider.HostCommandFileExecutorMakeFof(fileSystem)
}

// Every file command gives a program the same results on the OS backing
// and on the ram disk, decision D170.
func TestFunctionalFileSystemProviderBackingsAgree(t *testing.T) {
	want := fileScriptTranscript(fileScriptRun(t, fileProviderOsMake(t)))
	if got := fileScriptTranscript(fileScriptRun(t, fileprovider.HostCommandFileExecutorMakeFof(sandbox.FileSystemMemoryMake()))); got != want {
		t.Errorf("ram disk gave\n%s\nOS backing gave\n%s", got, want)
	}
	for _, line := range []string{
		"FileRead worked=true resource=0 integers=[5 0 0 0] bytes=\"hello\"\n",
		"FileRead worked=true resource=0 integers=[8 0 0 0] bytes=\"\\a\\x00\\x00\\x00\\x00\\x00\\x00\\x00\"\n",
		"FileRead worked=true resource=0 integers=[0 0 0 0] bytes=\"hello\\r\\nworld\\a\\x00\\x00\\x00\\x00\\x00\\x00\\x00\"\n",
		"DirectoryEntriesRead worked=true resource=0 integers=[0 0 0 0] bytes=\"a.bin\\ne/\\n\"\n",
		"FileSeek worked=true resource=0 integers=[20 0 0 0] bytes=\"\"\n",
		"FileReadAtOffset worked=true resource=0 integers=[6 0 0 0] bytes=\"ab\\x00\\x00ef\"\n",
		"FileReadAtOffset worked=false resource=0 integers=[1 0 0 0] bytes=\"f\"\n",
		"FileSeek worked=true resource=0 integers=[2 0 0 0] bytes=\"\"\n",
	} {
		if !strings.Contains(want, line) {
			t.Errorf("the transcript lacks %q:\n%s", line, want)
		}
	}
}

// fileCommandsGolden is the encoding of every command and result of the
// script on the ram disk, one line per step: the kind name, the command and
// the result in hex. Hex lines keep the file the same under any line ending
// conversion, and the comparison ignores CR.
func fileCommandsGolden(entries []fileScriptEntry) []byte {
	var out bytes.Buffer
	for _, entry := range entries {
		fmt.Fprintf(&out, "%s %x %x\n", hostcommand.HostCommandTypeNameReadFof(entry.fileScriptEntryCommand.HostCommandTypeCode), hostcommand.HostCommandEncodeFon(nil, &entry.fileScriptEntryCommand), hostcommand.HostCommandResultEncodeFon(nil, &entry.fileScriptEntryResult))
	}
	return out.Bytes()
}

func TestFunctionalFileSystemProviderGolden(t *testing.T) {
	got := fileCommandsGolden(fileScriptRun(t, fileprovider.HostCommandFileExecutorMakeFof(sandbox.FileSystemMemoryMake())))
	path := filepath.Join("testdata", "file-commands.txt")
	if *fileCommandsGoldenWrite {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want = bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))
	if !bytes.Equal(got, want) {
		t.Errorf("the file commands encode as\n%s\nwant\n%s", got, want)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(want)), "\n") {
		fields := strings.Fields(line)
		encoded, err := hex.DecodeString(fields[1])
		if err != nil {
			t.Fatal(err)
		}
		var command hostcommand.HostCommand
		if used, code := hostcommand.HostCommandDecodeFon(encoded, &command); code != hostcommand.HostCommandDecodeErrorCodeNone || used != len(encoded) || string(hostcommand.HostCommandTypeNameReadFof(command.HostCommandTypeCode)) != fields[0] {
			t.Errorf("%s: decodes with code %d, %d of %d bytes", line, code, used, len(encoded))
		}
	}
}

func TestFunctionalFileSystemProviderClass(t *testing.T) {
	providers := []struct {
		provider *fileprovider.HostCommandFileExecutor
		name     string
		class    hostcommand.HostCommandClass
	}{
		{fileProviderOsMake(t), "host", hostcommand.HostCommandClassHostState},
		{fileprovider.HostCommandFileExecutorMakeFof(sandbox.FileSystemMemoryMake()), "memory", hostcommand.HostCommandClassPure},
		{&fileprovider.HostCommandFileExecutor{}, "none", hostcommand.HostCommandClassPure},
	}
	for _, test := range providers {
		for _, row := range hostcommand.HostCommandTypeTable {
			want := row.HostCommandTypeTableRowClass
			if row.HostCommandTypeTableRowGroup == hostcommand.HostCommandGroupFile {
				want = test.class
			}
			if got := test.provider.HostCommandExecutorCommandClassReadFof(row.HostCommandTypeTableRowTypeCode); got != want {
				t.Errorf("%s: %s is %s, want %s", test.name, row.HostCommandTypeTableRowName, hostcommand.HostCommandClassNameReadFof(got), hostcommand.HostCommandClassNameReadFof(want))
			}
		}
	}
}

// fileProviderMemoryResource opens a file of 8 bytes on a ram disk and
// returns its provider and handle.
func fileProviderMemoryResource(t testing.TB) (*fileprovider.HostCommandFileExecutor, int64) {
	provider := fileprovider.HostCommandFileExecutorMakeFof(sandbox.FileSystemMemoryMake())
	provider.HostCommandFileExecutorFiles = &fileprovider.HostCommandFileExecutorState{}
	var result hostcommand.HostCommandResult
	command := hostcommand.HostCommandFileOpenMakeFof([]byte("a"), hostcommand.HostCommandFileOpenModeCreate)
	provider.HostCommandExecutorCommandExecuteFon(&command, &result)
	if result.HostCommandResultCode != 0 {
		t.Fatalf("open gives code %d", result.HostCommandResultCode)
	}
	resource := result.HostCommandResultResource
	command = hostcommand.HostCommandFileWriteMakeFof(resource, make([]byte, 8))
	provider.HostCommandExecutorCommandExecuteFon(&command, &result)
	t.Cleanup(func() {
		provider.HostCommandFileExecutorFiles.HostCommandFileExecutorStateTable.FileClose(int32(resource))
	})
	return provider, resource
}

// BenchmarkFileI32Direct is an i32 write and read the way the file opcodes
// did them before commands: binary.Write and binary.Read on the handle.
func BenchmarkFileI32Direct(b *testing.B) {
	provider, resource := fileProviderMemoryResource(b)
	table := &provider.HostCommandFileExecutorFiles.HostCommandFileExecutorStateTable
	file := table.FileGet(int32(resource))
	var value int32
	b.ReportAllocs()
	for b.Loop() {
		table.FileSeek(int32(resource), 0, io.SeekStart)
		if binary.Write(file, binary.LittleEndian, int32(7)) != nil {
			b.Fatal("write")
		}
		table.FileSeek(int32(resource), 0, io.SeekStart)
		if binary.Read(file, binary.LittleEndian, &value) != nil {
			b.Fatal("read")
		}
	}
}

// BenchmarkFileI32Command is the same i32 write and read as four commands
// on the provider, as the file opcodes run them now.
func BenchmarkFileI32Command(b *testing.B) {
	provider, resource := fileProviderMemoryResource(b)
	var command hostcommand.HostCommand
	var result hostcommand.HostCommandResult
	encoded := make([]byte, 0, 8)
	var value int32
	b.ReportAllocs()
	for b.Loop() {
		command = hostcommand.HostCommandFileSeekMakeFof(resource, 0, io.SeekStart)
		provider.HostCommandExecutorCommandExecuteFon(&command, &result)
		encoded = binary.LittleEndian.AppendUint32(encoded[:0], 7)
		command = hostcommand.HostCommandFileWriteMakeFof(resource, encoded)
		provider.HostCommandExecutorCommandExecuteFon(&command, &result)
		if result.HostCommandResultCode != 0 {
			b.Fatal("write")
		}
		command = hostcommand.HostCommandFileSeekMakeFof(resource, 0, io.SeekStart)
		provider.HostCommandExecutorCommandExecuteFon(&command, &result)
		command = hostcommand.HostCommandFileReadMakeFof(resource, 4)
		provider.HostCommandExecutorCommandExecuteFon(&command, &result)
		if result.HostCommandResultCode != 0 {
			b.Fatal("read")
		}
		value = int32(binary.LittleEndian.Uint32(result.HostCommandResultBytes))
	}
	_ = value
}
