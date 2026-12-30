// Package cxabi is the base of the CX host ABI, docs/CxHostAbi.md. A command
// is one struct in the ring of a program, and a CxAbiHost executes it in place.
package cxabi

//go:generate go run ../t2-cx-tools-cxabicommandstructoffsets -root ..

// CxAbiCommandStructDefinitionCxHostAbiTable is every command of cx-host-abi in number order. The numbers left out
// are planned for network, sound and graphics. Run make
// generate-hostabi after a change. Read only.
var CxAbiCommandStructDefinitionCxHostAbiTable = [...]CxAbiCommandStructDefinition{
	{0x0001, "command-struct-test_calculate-i64-sum-and-product", []CxAbiCommandStructFieldNameText{"input_i64_left_operand", "input_i64_right_operand"}, []CxAbiCommandStructFieldNameText{"output_i64_sum", "output_i64_product"}, ""},
	{0x8002, "string_create", []CxAbiCommandStructFieldNameText{"input_string_byte_count"}, []CxAbiCommandStructFieldNameText{"output_string_gid"}, "input_string_bytes"},
	{0x0003, "string_remove-reference", []CxAbiCommandStructFieldNameText{"input_string_gid"}, nil, ""},
	{0x0004, "byte-buffer_create", []CxAbiCommandStructFieldNameText{"input_byte_buffer_byte_count"}, []CxAbiCommandStructFieldNameText{"output_byte_buffer_gid", "output_byte_buffer_first_byte_offset_from_byte_buffer_memory_start"}, ""},
	{0x0005, "byte-buffer_add-reference", []CxAbiCommandStructFieldNameText{"input_byte_buffer_gid"}, nil, ""},
	{0x0006, "byte-buffer_remove-reference", []CxAbiCommandStructFieldNameText{"input_byte_buffer_gid"}, nil, ""},
	{0x8007, "byte-buffer_write-bytes-from-command-struct", []CxAbiCommandStructFieldNameText{"input_byte_buffer_gid", "input_byte_buffer_first_byte_offset_from_byte_buffer_start", "input_byte_buffer_byte_count_to_write"}, nil, "input_byte_buffer_bytes_to_write"},
	{0x8008, "byte-buffer_read-bytes-to-command-struct", []CxAbiCommandStructFieldNameText{"input_byte_buffer_gid", "input_byte_buffer_first_byte_offset_from_byte_buffer_start", "input_byte_buffer_byte_count_to_read"}, nil, "output_byte_buffer_bytes_read"},
	{0x0009, "os-file_open-with-read-access", []CxAbiCommandStructFieldNameText{"input_os_file_path_string_gid"}, []CxAbiCommandStructFieldNameText{"output_os_file_descriptor"}, ""},
	{0x000A, "os-file_open-with-write-access", []CxAbiCommandStructFieldNameText{"input_os_file_path_string_gid"}, []CxAbiCommandStructFieldNameText{"output_os_file_descriptor"}, ""},
	{0x000B, "os-file_open-with-append-access", []CxAbiCommandStructFieldNameText{"input_os_file_path_string_gid"}, []CxAbiCommandStructFieldNameText{"output_os_file_descriptor"}, ""},
	{0x000C, "os-file_create", []CxAbiCommandStructFieldNameText{"input_os_file_path_string_gid"}, []CxAbiCommandStructFieldNameText{"output_os_file_descriptor"}, ""},
	{0x000D, "os-file-descriptor_close", []CxAbiCommandStructFieldNameText{"input_os_file_descriptor"}, nil, ""},
	{0x000E, "os-file-descriptor_read-bytes-to-byte-buffer", []CxAbiCommandStructFieldNameText{"input_os_file_descriptor", "input_os_file_read_first_byte_offset_from_file_start", "input_byte_buffer_gid", "input_byte_buffer_first_byte_offset_from_byte_buffer_start", "input_os_file_byte_count_to_read"}, []CxAbiCommandStructFieldNameText{"output_os_file_byte_count_read"}, ""},
	{0x000F, "os-file-descriptor_write-bytes-from-byte-buffer", []CxAbiCommandStructFieldNameText{"input_os_file_descriptor", "input_os_file_write_first_byte_offset_from_file_start", "input_byte_buffer_gid", "input_byte_buffer_first_byte_offset_from_byte_buffer_start", "input_os_file_byte_count_to_write"}, []CxAbiCommandStructFieldNameText{"output_os_file_byte_count_written"}, ""},
	{0x0010, "os-file-descriptor_read-file-byte-count", []CxAbiCommandStructFieldNameText{"input_os_file_descriptor"}, []CxAbiCommandStructFieldNameText{"output_os_file_byte_count"}, ""},
	{0x0011, "os-file_remove", []CxAbiCommandStructFieldNameText{"input_os_file_path_string_gid"}, nil, ""},
	{0x0012, "os-directory-tree_create", []CxAbiCommandStructFieldNameText{"input_os_directory_path_string_gid"}, nil, ""},
	{0x0013, "os-directory_read-entry-names-to-byte-buffer", []CxAbiCommandStructFieldNameText{"input_os_directory_path_string_gid", "input_byte_buffer_gid", "input_byte_buffer_first_byte_offset_from_byte_buffer_start", "input_os_directory_entry_names_byte_count_to_read"}, []CxAbiCommandStructFieldNameText{"output_os_directory_entry_count", "output_os_directory_entry_names_byte_count_read"}, ""},
	{0x001A, "clock-monotonic_read-nanoseconds", nil, []CxAbiCommandStructFieldNameText{"output_clock_monotonic_nanoseconds_since_run_start"}, ""},
	{0x001B, "random-number_generate-i64", nil, []CxAbiCommandStructFieldNameText{"output_random_number_i64"}, ""},
	{0x0029, "clock-wall_read-nanoseconds", nil, []CxAbiCommandStructFieldNameText{"output_clock_wall_nanoseconds_since_1970_utc"}, ""},
	{0x002A, "clock-monotonic_wait-nanoseconds", []CxAbiCommandStructFieldNameText{"input_clock_monotonic_nanoseconds_to_wait"}, nil, ""},
	{0x002B, "os-file-descriptor_sync-written-bytes-to-disk", []CxAbiCommandStructFieldNameText{"input_os_file_descriptor"}, nil, ""},
	{0x002C, "os-file_open-with-read-write-access", []CxAbiCommandStructFieldNameText{"input_os_file_path_string_gid"}, []CxAbiCommandStructFieldNameText{"output_os_file_descriptor"}, ""},
	{0x002D, "os-directory-tree_remove", []CxAbiCommandStructFieldNameText{"input_os_directory_path_string_gid"}, nil, ""},
	{0x002E, "os-working-directory_read-path-to-byte-buffer", []CxAbiCommandStructFieldNameText{"input_byte_buffer_gid", "input_byte_buffer_first_byte_offset_from_byte_buffer_start", "input_os_working_directory_path_byte_count_to_read"}, []CxAbiCommandStructFieldNameText{"output_os_working_directory_path_byte_count", "output_os_working_directory_path_byte_count_read"}, ""},
	{0x802F, "os-file-descriptor_write-bytes-from-command-struct", []CxAbiCommandStructFieldNameText{"input_os_file_descriptor", "input_os_file_write_first_byte_offset_from_file_start", "input_os_file_byte_count_to_write"}, []CxAbiCommandStructFieldNameText{"output_os_file_byte_count_written"}, "input_os_file_bytes_to_write"},
	{0x8030, "os-file-descriptor_read-bytes-to-command-struct", []CxAbiCommandStructFieldNameText{"input_os_file_descriptor", "input_os_file_read_first_byte_offset_from_file_start", "input_os_file_byte_count_to_read"}, []CxAbiCommandStructFieldNameText{"output_os_file_byte_count_read"}, "output_os_file_bytes_read"},
	{0x0031, "standard-input_read-bytes-to-byte-buffer", []CxAbiCommandStructFieldNameText{"input_byte_buffer_gid", "input_byte_buffer_first_byte_offset_from_byte_buffer_start", "input_standard_input_byte_count_to_read"}, []CxAbiCommandStructFieldNameText{"output_standard_input_byte_count_read"}, ""},
	{0x8032, "standard-input_read-bytes-to-command-struct", []CxAbiCommandStructFieldNameText{"input_standard_input_byte_count_to_read"}, []CxAbiCommandStructFieldNameText{"output_standard_input_byte_count_read"}, "output_standard_input_bytes_read"},
}
