package sourcechecks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fixtureAbiCommandTable has names that Synth refused on 2026-12-29 and the names in their place.
const fixtureAbiCommandTable = `package cxabi

var commandTable = [...]CxAbiCommandStructDefinition{
	{0x0001, "os-file-descriptor_read-bytes-to-byte-buffer", []CxAbiCommandStructFieldNameText{"input_os_file_descriptor", "input_os_file_read_first_byte_offset_from_file_start", "input_byte_buffer_gid", "input_os_file_byte_count_to_read"}, []CxAbiCommandStructFieldNameText{"output_os_file_byte_count_read"}, ""},
	{0x8002, "string_create", []CxAbiCommandStructFieldNameText{"input_string_byte_count"}, []CxAbiCommandStructFieldNameText{"output_string_gid"}, "input_string_bytes"},
	{0x0003, "file_bytes-read", []CxAbiCommandStructFieldNameText{"byte_count", "input_byte_count", "input_file_position", "input_os_file_byte_count_requested", "input_file_handle", "input_file_descriptor", "input_gid"}, []CxAbiCommandStructFieldNameText{"output_os_file_byte_count_completed", "input_string_gid", "output_buffer_address", "output_wait_nanoseconds", "output_string_bytes"}, "input_string_text"},
	{0x0004, "string_reference-remove", nil, nil, ""},
	{0x0005, "context_create", nil, []CxAbiCommandStructFieldNameText{"output_string_byte_offset", "output_sum"}, ""},
	{0x0006, "file-handle_close", fieldNames(), nil, ""},
	{0x0007, commandName, nil, nil, ""},
}
`

// fixtureAbiServerTable is a table of another package with keyed rows.
const fixtureAbiServerTable = `package server

import cxabi "example.org/cxabi"

var serverTable = []cxabi.CxAbiCommandStructDefinition{
	{CxAbiCommandStructDefinitionNameText: "agent-key_comparison", CxAbiCommandStructDefinitionInputFieldNames: []cxabi.CxAbiCommandStructFieldNameText{"input_token_count"}},
}
`

const fixtureOpcodeTable = `package opcodetable

var OpcodeLifecycleTable = [...]OpcodeLifecycle{
	{1, "identity", 0, 0, 0},
	{2, "gl.BufferData", 0, 0, 0},
	{3, "os.ReadStr", 0, 0, 0},
	{4, "os.OldRead", 0, 7, 0},
	{5, "os.FileDescriptorTextFof", 0, 0, 0},
	{6, "os.ReadFon", 0, 0, 0},
	{7, "json.TokenDataReadFon", 0, 0, 0},
	{8, "json.FileDescriptorReadFon", 0, 0, 0},
	{9, "cx-host-abi.string_create", 0, 0, 0},
	{10, "os.FileDescriptorReadI64", 0, 0, 0},
	{11, "net.SocketClose", 0, 0, 0},
	{12, "net.CloseSocket", 0, 0, 0},
	{13, "string.Concatenate", 0, 0, 0},
	{14, "string.BytesConcatenateFof", 0, 0, 0},
	{15, "regexp.Regexp.FindFirstMatchText", 0, 0, 0},
	{16, "i32.add", 0, 0, 0},
	{17, "json.TokenDataRead", 0, 0, 0},
	{18, "os.FileDescriptorText", 0, 0, 0},
}
`

const fixtureLibraryFunctionTable = `package opcodetable

var LibraryFunctionLifecycleTable = [...]LibraryFunctionLifecycle{
	{LibraryCodeFile, 1, "os.Open", 7, 8, 9},
	{LibraryCodeOsproc, 1, "osproc.Run", 7, 0, 0},
	{LibraryCodeCxshell, 1, "cxshell.ShellScriptExecute", 7, 0, 0},
}
`

func TestFunctionalNamesCheckStrings(test *testing.T) {
	repositoryPath := fixtureRepositoryWrite(test, map[string]string{
		"t0-cx-runtime-abi-between-program-and-host/table.go":     fixtureAbiCommandTable,
		"t2-cx-operating-system-access-server/table.go":           fixtureAbiServerTable,
		"t2-cx-operating-system-access-server/table_test.go":      strings.Replace(fixtureAbiServerTable, "serverTable", "testTable", 1),
		"t1-cx-compiler-opcode-table/opcode-lifecycle-table.go":   fixtureOpcodeTable,
		"t1-cx-compiler-opcode-table/library-table.go":            fixtureLibraryFunctionTable,
		"docker/cx-playground-server.dockerfile":                  "FROM scratch\n",
		"docker/Dockerfile":                                       "FROM scratch\n",
		"Dockerfile":                                              "FROM scratch\n",
		"t0-cx-built-in-package-demo/android-emulator.dockerfile": "FROM scratch\n",
		"vendor/example.org/module/Dockerfile":                    "FROM scratch\n",
	})
	allowlistPath := filepath.Join(test.TempDir(), "allowlist.txt")
	allowlist := "t1-cx-compiler-opcode-table/opcode-lifecycle-table.go|opcode||os.ReadStr\n"
	if err := os.WriteFile(allowlistPath, []byte(allowlist), 0o600); err != nil {
		test.Fatal(err)
	}
	clean, output := namesCheckOutput(test, repositoryPath, allowlistPath)
	output = strings.ReplaceAll(output, "name breaks the Naming section of AGENTS.md, rename it: ", "")
	want := `Dockerfile|docker_file||Dockerfile  (Docker file outside of docker/, R28)
docker/Dockerfile|docker_file||Dockerfile  (Docker file not named IMAGE.dockerfile, R28)
t0-cx-built-in-package-demo/android-emulator.dockerfile|docker_file||android-emulator.dockerfile  (Docker file outside of docker/, R28)
t0-cx-runtime-abi-between-program-and-host/table.go|abi_command||context_create  (object context does not say of what, R21)
t0-cx-runtime-abi-between-program-and-host/table.go|abi_command||expression commandName  (command not object_verb-information, R21)
t0-cx-runtime-abi-between-program-and-host/table.go|abi_command||file-handle_close  (handle, R27 takes os_file_descriptor)
t0-cx-runtime-abi-between-program-and-host/table.go|abi_command||file_bytes-read  (bytes is not a verb, R21 has the verb after the object)
t0-cx-runtime-abi-between-program-and-host/table.go|abi_command||string_reference-remove  (reference is not a verb, R21 has the verb after the object)
t0-cx-runtime-abi-between-program-and-host/table.go|abi_field_bytes|file_bytes-read|input_string_text  (last field without the word bytes, R22)
t0-cx-runtime-abi-between-program-and-host/table.go|abi_field_input|file-handle_close|expression fieldNames()  (field without the prefix input_ or output_, R23)
t0-cx-runtime-abi-between-program-and-host/table.go|abi_field_input|file_bytes-read|byte_count  (field without the prefix input_ or output_, R23)
t0-cx-runtime-abi-between-program-and-host/table.go|abi_field_input|file_bytes-read|input_byte_count  (count does not say of what, R24)
t0-cx-runtime-abi-between-program-and-host/table.go|abi_field_input|file_bytes-read|input_file_descriptor  (descriptor, R27 takes os_file_descriptor)
t0-cx-runtime-abi-between-program-and-host/table.go|abi_field_input|file_bytes-read|input_file_handle  (handle, R27 takes os_file_descriptor)
t0-cx-runtime-abi-between-program-and-host/table.go|abi_field_input|file_bytes-read|input_file_position  (position, R24 takes an offset that says which byte and from where)
t0-cx-runtime-abi-between-program-and-host/table.go|abi_field_input|file_bytes-read|input_gid  (gid does not say of what, R24)
t0-cx-runtime-abi-between-program-and-host/table.go|abi_field_input|file_bytes-read|input_os_file_byte_count_requested  (requested, R26 takes to_read or to_write)
t0-cx-runtime-abi-between-program-and-host/table.go|abi_field_output|context_create|output_string_byte_offset  (offset does not say which byte and from where, R25)
t0-cx-runtime-abi-between-program-and-host/table.go|abi_field_output|context_create|output_sum  (sum does not say of what, R24)
t0-cx-runtime-abi-between-program-and-host/table.go|abi_field_output|file_bytes-read|input_string_gid  (prefix input_ in the other group of fields, R23)
t0-cx-runtime-abi-between-program-and-host/table.go|abi_field_output|file_bytes-read|output_buffer_address  (address does not say of what, R24)
t0-cx-runtime-abi-between-program-and-host/table.go|abi_field_output|file_bytes-read|output_os_file_byte_count_completed  (completed, R26 takes read or written)
t0-cx-runtime-abi-between-program-and-host/table.go|abi_field_output|file_bytes-read|output_string_bytes  (bytes before the last field, R22)
t0-cx-runtime-abi-between-program-and-host/table.go|abi_field_output|file_bytes-read|output_wait_nanoseconds  (nanoseconds does not say of what, R24)
t1-cx-compiler-opcode-table/library-table.go|opcode||osproc.Run  (no verb, C7 has object, verb, information)
t1-cx-compiler-opcode-table/opcode-lifecycle-table.go|opcode||json.FileDescriptorReadFon  (Fof and Fon are ends of file names, C7)
t1-cx-compiler-opcode-table/opcode-lifecycle-table.go|opcode||json.TokenDataRead  (vague word data)
t1-cx-compiler-opcode-table/opcode-lifecycle-table.go|opcode||json.TokenDataReadFon  (Fof and Fon are ends of file names, C7)
t1-cx-compiler-opcode-table/opcode-lifecycle-table.go|opcode||net.CloseSocket  (close does not say of what, Q1)
t1-cx-compiler-opcode-table/opcode-lifecycle-table.go|opcode||os.FileDescriptorText  (no verb, C7 has object, verb, information)
t1-cx-compiler-opcode-table/opcode-lifecycle-table.go|opcode||os.FileDescriptorTextFof  (Fof and Fon are ends of file names, C7)
t1-cx-compiler-opcode-table/opcode-lifecycle-table.go|opcode||os.ReadFon  (Fof and Fon are ends of file names, C7)
t1-cx-compiler-opcode-table/opcode-lifecycle-table.go|opcode||string.BytesConcatenateFof  (Fof and Fon are ends of file names, C7)
t2-cx-operating-system-access-server/table.go|abi_command||agent-key_comparison  (comparison is not a verb, R21 has the verb after the object)
t2-cx-operating-system-access-server/table.go|abi_field_input|agent-key_comparison|input_token_count  (count does not say of what, R24)
1 allowlisted names
`
	if clean || output != want {
		test.Errorf("clean %t, output\n%s\nwant findings\n%s", clean, output, want)
	}
}
