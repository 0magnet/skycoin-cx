// Package cxabi is the base of the CX host ABI, docs/CxHostAbi.md. A command
// is one struct in the ring of a program, and a CxAbiHost executes it in place.
package cxabi

//go:generate go run ../t2-cx-tools-cxabicommandstructoffsets -root ..

// CxAbiCommandStructDefinitionCxHostAbiTable is every command of cx-host-abi in number order. The numbers left out
// are planned for the network, sound and graphics. Run make
// generate-hostabi after a change. Read only.
var CxAbiCommandStructDefinitionCxHostAbiTable = [...]CxAbiCommandStructDefinition{
	{0x0001, "test_sum-product-calculate", []CxAbiCommandStructFieldNameText{"first_number", "second_number"}, []CxAbiCommandStructFieldNameText{"sum", "product"}, CxAbiCommandStructVariableBytesDirectionNone},
	{0x8002, "string_create", []CxAbiCommandStructFieldNameText{"byte_count"}, []CxAbiCommandStructFieldNameText{"string_gid"}, CxAbiCommandStructVariableBytesDirectionInput},
	{0x0003, "string_reference-remove", []CxAbiCommandStructFieldNameText{"string_gid"}, nil, CxAbiCommandStructVariableBytesDirectionNone},
	{0x0004, "byte-buffer_create", []CxAbiCommandStructFieldNameText{"byte_count"}, []CxAbiCommandStructFieldNameText{"buffer_gid", "buffer_address"}, CxAbiCommandStructVariableBytesDirectionNone},
	{0x0005, "byte-buffer_reference-add", []CxAbiCommandStructFieldNameText{"buffer_gid"}, nil, CxAbiCommandStructVariableBytesDirectionNone},
	{0x0006, "byte-buffer_reference-remove", []CxAbiCommandStructFieldNameText{"buffer_gid"}, nil, CxAbiCommandStructVariableBytesDirectionNone},
	{0x8007, "byte-buffer_bytes-write", []CxAbiCommandStructFieldNameText{"buffer_gid", "buffer_position", "byte_count"}, nil, CxAbiCommandStructVariableBytesDirectionInput},
	{0x8008, "byte-buffer_bytes-read", []CxAbiCommandStructFieldNameText{"buffer_gid", "buffer_position", "byte_count"}, nil, CxAbiCommandStructVariableBytesDirectionOutput},
	{0x0009, "file_read-access-open", []CxAbiCommandStructFieldNameText{"path_string_gid"}, []CxAbiCommandStructFieldNameText{"file_gid"}, CxAbiCommandStructVariableBytesDirectionNone},
	{0x000A, "file_write-access-open", []CxAbiCommandStructFieldNameText{"path_string_gid"}, []CxAbiCommandStructFieldNameText{"file_gid"}, CxAbiCommandStructVariableBytesDirectionNone},
	{0x000B, "file_append-access-open", []CxAbiCommandStructFieldNameText{"path_string_gid"}, []CxAbiCommandStructFieldNameText{"file_gid"}, CxAbiCommandStructVariableBytesDirectionNone},
	{0x000C, "file_create", []CxAbiCommandStructFieldNameText{"path_string_gid"}, []CxAbiCommandStructFieldNameText{"file_gid"}, CxAbiCommandStructVariableBytesDirectionNone},
	{0x000D, "file_close", []CxAbiCommandStructFieldNameText{"file_gid"}, nil, CxAbiCommandStructVariableBytesDirectionNone},
	{0x000E, "file_bytes-read", []CxAbiCommandStructFieldNameText{"file_gid", "file_position", "buffer_gid", "buffer_position", "byte_count"}, []CxAbiCommandStructFieldNameText{"byte_count_read"}, CxAbiCommandStructVariableBytesDirectionNone},
	{0x000F, "file_bytes-write", []CxAbiCommandStructFieldNameText{"file_gid", "file_position", "buffer_gid", "buffer_position", "byte_count"}, []CxAbiCommandStructFieldNameText{"byte_count_written"}, CxAbiCommandStructVariableBytesDirectionNone},
	{0x0010, "file_byte-count-read", []CxAbiCommandStructFieldNameText{"file_gid"}, []CxAbiCommandStructFieldNameText{"file_byte_count"}, CxAbiCommandStructVariableBytesDirectionNone},
	{0x0011, "file_remove", []CxAbiCommandStructFieldNameText{"path_string_gid"}, nil, CxAbiCommandStructVariableBytesDirectionNone},
	{0x0012, "file-directory_tree-create", []CxAbiCommandStructFieldNameText{"path_string_gid"}, nil, CxAbiCommandStructVariableBytesDirectionNone},
	{0x0013, "file-directory_entries-read", []CxAbiCommandStructFieldNameText{"path_string_gid", "buffer_gid", "buffer_position", "byte_count"}, []CxAbiCommandStructFieldNameText{"entry_count", "byte_count_written"}, CxAbiCommandStructVariableBytesDirectionNone},
	{0x001A, "clock-monotonic_nanoseconds-read", nil, []CxAbiCommandStructFieldNameText{"nanoseconds"}, CxAbiCommandStructVariableBytesDirectionNone},
	{0x001B, "random-number_i64-generate", nil, []CxAbiCommandStructFieldNameText{"number"}, CxAbiCommandStructVariableBytesDirectionNone},
	{0x0029, "clock-wall_nanoseconds-read", nil, []CxAbiCommandStructFieldNameText{"nanoseconds"}, CxAbiCommandStructVariableBytesDirectionNone},
	{0x002A, "clock-monotonic_nanoseconds-wait", []CxAbiCommandStructFieldNameText{"wait_nanoseconds"}, nil, CxAbiCommandStructVariableBytesDirectionNone},
	{0x002B, "file_bytes-sync", []CxAbiCommandStructFieldNameText{"file_gid"}, nil, CxAbiCommandStructVariableBytesDirectionNone},
	{0x002C, "file_read-write-access-open", []CxAbiCommandStructFieldNameText{"path_string_gid"}, []CxAbiCommandStructFieldNameText{"file_gid"}, CxAbiCommandStructVariableBytesDirectionNone},
	{0x002D, "file-directory_tree-remove", []CxAbiCommandStructFieldNameText{"path_string_gid"}, nil, CxAbiCommandStructVariableBytesDirectionNone},
	{0x002E, "file-directory-working_path-read", []CxAbiCommandStructFieldNameText{"buffer_gid", "buffer_position", "byte_count"}, []CxAbiCommandStructFieldNameText{"path_byte_count", "byte_count_written"}, CxAbiCommandStructVariableBytesDirectionNone},
}
