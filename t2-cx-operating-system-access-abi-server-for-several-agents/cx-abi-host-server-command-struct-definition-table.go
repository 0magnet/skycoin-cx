package cxabihostserver

import cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"

// The type of each command of the server. An agent sends these structs. The CX code in
// the server has no opcode for them.
const (
	CxAbiHostServerCommandStructTypeCodeAgentIdentifyByAgentKey  cxabi.CxAbiCommandStructTypeCode = 0x8201
	CxAbiHostServerCommandStructTypeCodeHostStateCreate          cxabi.CxAbiCommandStructTypeCode = 0x0202
	CxAbiHostServerCommandStructTypeCodeHostStateRemove          cxabi.CxAbiCommandStructTypeCode = 0x0203
	CxAbiHostServerCommandStructTypeCodeCxIrRunStartFromCxSource cxabi.CxAbiCommandStructTypeCode = 0x8204
	CxAbiHostServerCommandStructTypeCodeCxIrRunWaitForExitCode   cxabi.CxAbiCommandStructTypeCode = 0x0205
	CxAbiHostServerCommandStructTypeCodeCxIrRunReadPrintedBytes  cxabi.CxAbiCommandStructTypeCode = 0x8206
	CxAbiHostServerCommandStructTypeCodeCxIrRunStop              cxabi.CxAbiCommandStructTypeCode = 0x0207
)

// The offsets of the fields of each command, and of the bytes after them.
const (
	CxAbiHostServerAgentIdentifyByAgentKeyInputAgentKeyByteCountOffset                               = 16
	CxAbiHostServerAgentIdentifyByAgentKeyInputAgentKeyBytesOffset                                   = 24
	CxAbiHostServerHostStateCreateInputRandomNumberGeneratorSeedOffset                               = 16
	CxAbiHostServerHostStateCreateInputClockWallStartNanosecondsSince1970UtcOffset                   = 24
	CxAbiHostServerHostStateCreateOutputHostStateGidOffset                                           = 32
	CxAbiHostServerHostStateRemoveInputHostStateGidOffset                                            = 16
	CxAbiHostServerCxIrRunStartFromCxSourceInputHostStateGidOffset                                   = 16
	CxAbiHostServerCxIrRunStartFromCxSourceInputCxSourceByteCountOffset                              = 24
	CxAbiHostServerCxIrRunStartFromCxSourceInputCxSourceBytesOffset                                  = 32
	CxAbiHostServerCxIrRunWaitForExitCodeInputHostStateGidOffset                                     = 16
	CxAbiHostServerCxIrRunWaitForExitCodeOutputCxIrRunExitCodeOffset                                 = 24
	CxAbiHostServerCxIrRunReadPrintedBytesInputHostStateGidOffset                                    = 16
	CxAbiHostServerCxIrRunReadPrintedBytesInputCxIrRunPrintedFirstByteOffsetFromRunOutputStartOffset = 24
	CxAbiHostServerCxIrRunReadPrintedBytesInputCxIrRunPrintedByteCountToReadOffset                   = 32
	CxAbiHostServerCxIrRunReadPrintedBytesOutputCxIrRunPrintedByteCountReadOffset                    = 40
	CxAbiHostServerCxIrRunReadPrintedBytesOutputCxIrRunPrintedBytesReadOffset                        = 48
	CxAbiHostServerCxIrRunStopInputHostStateGidOffset                                                = 16
)

// CxAbiHostServerCommandStructDefinitionTable is every command of cx-abi-host-server in
// number order, see docs/CxAbiHostServer.md. Read only.
var CxAbiHostServerCommandStructDefinitionTable = [...]cxabi.CxAbiCommandStructDefinition{
	{CxAbiCommandStructDefinitionTypeCode: 0x8201, CxAbiCommandStructDefinitionNameText: "agent_identify-by-agent-key", CxAbiCommandStructDefinitionInputFieldNames: []cxabi.CxAbiCommandStructFieldNameText{"input_agent_key_byte_count"}, CxAbiCommandStructDefinitionOutputFieldNames: nil, CxAbiCommandStructDefinitionBytesFieldName: "input_agent_key_bytes"},
	{CxAbiCommandStructDefinitionTypeCode: 0x0202, CxAbiCommandStructDefinitionNameText: "host-state_create", CxAbiCommandStructDefinitionInputFieldNames: []cxabi.CxAbiCommandStructFieldNameText{"input_random_number_generator_seed", "input_clock_wall_start_nanoseconds_since_1970_utc"}, CxAbiCommandStructDefinitionOutputFieldNames: []cxabi.CxAbiCommandStructFieldNameText{"output_host_state_gid"}, CxAbiCommandStructDefinitionBytesFieldName: ""},
	{CxAbiCommandStructDefinitionTypeCode: 0x0203, CxAbiCommandStructDefinitionNameText: "host-state_remove", CxAbiCommandStructDefinitionInputFieldNames: []cxabi.CxAbiCommandStructFieldNameText{"input_host_state_gid"}, CxAbiCommandStructDefinitionOutputFieldNames: nil, CxAbiCommandStructDefinitionBytesFieldName: ""},
	{CxAbiCommandStructDefinitionTypeCode: 0x8204, CxAbiCommandStructDefinitionNameText: "cx-ir-run_start-from-cx-source", CxAbiCommandStructDefinitionInputFieldNames: []cxabi.CxAbiCommandStructFieldNameText{"input_host_state_gid", "input_cx_source_byte_count"}, CxAbiCommandStructDefinitionOutputFieldNames: nil, CxAbiCommandStructDefinitionBytesFieldName: "input_cx_source_bytes"},
	{CxAbiCommandStructDefinitionTypeCode: 0x0205, CxAbiCommandStructDefinitionNameText: "cx-ir-run_wait-for-exit-code", CxAbiCommandStructDefinitionInputFieldNames: []cxabi.CxAbiCommandStructFieldNameText{"input_host_state_gid"}, CxAbiCommandStructDefinitionOutputFieldNames: []cxabi.CxAbiCommandStructFieldNameText{"output_cx_ir_run_exit_code"}, CxAbiCommandStructDefinitionBytesFieldName: ""},
	{CxAbiCommandStructDefinitionTypeCode: 0x8206, CxAbiCommandStructDefinitionNameText: "cx-ir-run_read-printed-bytes", CxAbiCommandStructDefinitionInputFieldNames: []cxabi.CxAbiCommandStructFieldNameText{"input_host_state_gid", "input_cx_ir_run_printed_first_byte_offset_from_run_output_start", "input_cx_ir_run_printed_byte_count_to_read"}, CxAbiCommandStructDefinitionOutputFieldNames: []cxabi.CxAbiCommandStructFieldNameText{"output_cx_ir_run_printed_byte_count_read"}, CxAbiCommandStructDefinitionBytesFieldName: "output_cx_ir_run_printed_bytes_read"},
	{CxAbiCommandStructDefinitionTypeCode: 0x0207, CxAbiCommandStructDefinitionNameText: "cx-ir-run_stop", CxAbiCommandStructDefinitionInputFieldNames: []cxabi.CxAbiCommandStructFieldNameText{"input_host_state_gid"}, CxAbiCommandStructDefinitionOutputFieldNames: nil, CxAbiCommandStructDefinitionBytesFieldName: ""},
}

// cxAbiHostServerCommandStructDefinitionFindFof returns the row of commandType, false for an unknown one.
func cxAbiHostServerCommandStructDefinitionFindFof(commandType cxabi.CxAbiCommandStructTypeCode) (cxabi.CxAbiCommandStructDefinition, bool) {
	for _, definition := range CxAbiHostServerCommandStructDefinitionTable {
		if definition.CxAbiCommandStructDefinitionTypeCode == commandType {
			return definition, true
		}
	}
	return cxabi.CxAbiCommandStructDefinition{}, false
}

// cxAbiHostServerCommandStructFixedSizeBytesReadFof is the header and all fields of a command.
func cxAbiHostServerCommandStructFixedSizeBytesReadFof(definition cxabi.CxAbiCommandStructDefinition) int {
	return cxabi.CxAbiCommandStructHeaderSizeBytes + cxabi.CxAbiCommandStructFieldSizeBytes*(len(definition.CxAbiCommandStructDefinitionInputFieldNames)+len(definition.CxAbiCommandStructDefinitionOutputFieldNames))
}
