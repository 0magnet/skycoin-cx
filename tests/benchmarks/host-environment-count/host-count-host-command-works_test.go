package hostenvironmentcount

import "fmt"

// hostCountHostCommandWork is CX code that calls one command of cx-host-abi, or the two or three
// that belong together, such as the open and the close of a file.
type hostCountHostCommandWork struct {
	hostCountHostCommandWorkName   string
	hostCountHostCommandWorkRounds int
	hostCountHostCommandWorkBody   string
}

const (
	hostCountHostCommandRoundsShort = 64 * 1024
	hostCountHostCommandRoundsLong  = 32 * 1024
)

// hostCountHostCommandWorks has every command of docs/CxHostAbi.md. The names of the works that
// tests/benchmarks/hostabi times too are the same as there.
var hostCountHostCommandWorks = []hostCountHostCommandWork{
	{"loop", hostCountHostCommandRoundsShort, `count = count + round`},
	{"sum-product-command", hostCountHostCommandRoundsShort, `count, moved, error = cx_host_abi.command_struct_test_calculate_i64_sum_and_product(round, 3L)`},
	{"clock-monotonic-read", hostCountHostCommandRoundsShort, `count, error = cx_host_abi.clock_monotonic_read_nanoseconds()`},
	{"clock-wall-read", hostCountHostCommandRoundsShort, `count, error = cx_host_abi.clock_wall_read_nanoseconds()`},
	{"clock-monotonic-wait", hostCountHostCommandRoundsShort, `error = cx_host_abi.clock_monotonic_wait_nanoseconds(1000L)`},
	{"random-i64", hostCountHostCommandRoundsShort, `count, error = cx_host_abi.random_number_generate_i64()`},
	{"string-create-remove", hostCountHostCommandRoundsShort, `gid, error = cx_host_abi.string_create("data/input.bin")
		errors = errors + error
		error = cx_host_abi.string_remove_reference(gid)`},
	{"buffer-create-remove", hostCountHostCommandRoundsShort, `gid, address, error = cx_host_abi.byte_buffer_create(64L)
		errors = errors + error
		error = cx_host_abi.byte_buffer_remove_reference(gid)`},
	{"buffer-add-remove-reference", hostCountHostCommandRoundsShort, `error = cx_host_abi.byte_buffer_add_reference(buffer)
		errors = errors + error
		error = cx_host_abi.byte_buffer_remove_reference(buffer)`},
	{"4096-buffer-write-from-command-struct", hostCountHostCommandRoundsLong, `error = cx_host_abi.byte_buffer_write_bytes_from_command_struct(buffer, 0L, 4096L, bytes)`},
	{"4096-buffer-read-to-command-struct", hostCountHostCommandRoundsLong, `error = cx_host_abi.byte_buffer_read_bytes_to_command_struct(buffer, 0L, 4096L, bytes)`},
	{"file-open-read-close", hostCountHostCommandRoundsLong, `other, error = cx_host_abi.os_file_open_with_read_access(path)
		errors = errors + error
		error = cx_host_abi.os_file_descriptor_close(other)`},
	{"file-open-write-close", hostCountHostCommandRoundsLong, `other, error = cx_host_abi.os_file_open_with_write_access(path)
		errors = errors + error
		error = cx_host_abi.os_file_descriptor_close(other)`},
	{"file-open-append-close", hostCountHostCommandRoundsLong, `other, error = cx_host_abi.os_file_open_with_append_access(path)
		errors = errors + error
		error = cx_host_abi.os_file_descriptor_close(other)`},
	{"file-open-read-write-close", hostCountHostCommandRoundsLong, `other, error = cx_host_abi.os_file_open_with_read_write_access(path)
		errors = errors + error
		error = cx_host_abi.os_file_descriptor_close(other)`},
	{"file-create-close-remove", hostCountHostCommandRoundsLong, `other, error = cx_host_abi.os_file_create(otherPath)
		errors = errors + error + cx_host_abi.os_file_descriptor_close(other)
		error = cx_host_abi.os_file_remove(otherPath)`},
	{"16-write-command", hostCountHostCommandRoundsLong, `moved, error = cx_host_abi.os_file_descriptor_write_bytes_from_byte_buffer(file, 0L, buffer, 0L, 16L)`},
	{"4096-write-command", hostCountHostCommandRoundsLong, `moved, error = cx_host_abi.os_file_descriptor_write_bytes_from_byte_buffer(file, 0L, buffer, 0L, 4096L)`},
	{"16-read-command", hostCountHostCommandRoundsLong, `moved, error = cx_host_abi.os_file_descriptor_read_bytes_to_byte_buffer(file, 0L, buffer, 0L, 16L)`},
	{"4096-read-command", hostCountHostCommandRoundsLong, `moved, error = cx_host_abi.os_file_descriptor_read_bytes_to_byte_buffer(file, 0L, buffer, 0L, 4096L)`},
	{"4096-write-from-command-struct", hostCountHostCommandRoundsLong, `moved, error = cx_host_abi.os_file_descriptor_write_bytes_from_command_struct(file, 0L, 4096L, bytes)`},
	{"4096-read-to-command-struct", hostCountHostCommandRoundsLong, `moved, error = cx_host_abi.os_file_descriptor_read_bytes_to_command_struct(file, 0L, 4096L, bytes)`},
	{"file-byte-count-read", hostCountHostCommandRoundsShort, `count, error = cx_host_abi.os_file_descriptor_read_file_byte_count(file)`},
	{"file-sync", hostCountHostCommandRoundsShort, `error = cx_host_abi.os_file_descriptor_sync_written_bytes_to_disk(file)`},
	{"directory-create-remove", hostCountHostCommandRoundsLong, `error = cx_host_abi.os_directory_tree_create(otherPath)
		errors = errors + error
		error = cx_host_abi.os_directory_tree_remove(otherPath)`},
	{"directory-with-1-entry-read", hostCountHostCommandRoundsLong, `count, moved, error = cx_host_abi.os_directory_read_entry_names_to_byte_buffer(directory, buffer, 0L, 4096L)`},
	{"working-directory-read", hostCountHostCommandRoundsShort, `count, moved, error = cx_host_abi.os_working_directory_read_path_to_byte_buffer(buffer, 0L, 4096L)`},
	{"standard-input-read-at-its-end-to-buffer", hostCountHostCommandRoundsShort, `moved, error = cx_host_abi.standard_input_read_bytes_to_byte_buffer(buffer, 0L, 16L)`},
	{"standard-input-read-at-its-end-to-command-struct", hostCountHostCommandRoundsShort, `moved, error = cx_host_abi.standard_input_read_bytes_to_command_struct(16L, bytes)`},
}

// hostCountHostCommandWorkSourceText returns a program that does the work rounds times.
func (work hostCountHostCommandWork) hostCountHostCommandWorkSourceText(rounds int) string {
	return fmt.Sprintf(`package main

import "sys/cx_host_abi"

func main() {
	var bytes [4096]ui8
	var error i64
	var errors i64
	var count i64
	var moved i64
	var gid i64
	var other i64
	var address i64
	buffer, bufferAddress, bufferError := cx_host_abi.byte_buffer_create(4096L)
	path, pathError := cx_host_abi.string_create("directory/file")
	otherPath, otherError := cx_host_abi.string_create("other")
	directory, directoryError := cx_host_abi.string_create("directory")
	errors = bufferError + pathError + otherError + directoryError + cx_host_abi.os_directory_tree_create(directory)
	created, createError := cx_host_abi.os_file_create(path)
	errors = errors + createError
	moved, error = cx_host_abi.os_file_descriptor_write_bytes_from_byte_buffer(created, 0L, buffer, 0L, 4096L)
	errors = errors + error + cx_host_abi.os_file_descriptor_close(created)
	file, fileError := cx_host_abi.os_file_open_with_read_write_access(path)
	errors = errors + fileError
	for round := 0L; round < %dL; round++ {
		%s
		errors = errors + error
	}
	printf("errors %%d\n", errors)
}
`, rounds, work.hostCountHostCommandWorkBody)
}
