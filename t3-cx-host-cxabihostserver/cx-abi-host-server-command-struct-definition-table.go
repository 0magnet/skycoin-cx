package cxabihostserver

import cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"

// The type of each command of the server. An agent sends these structs. The CX code in
// the server has no opcode for them.
const (
	CxAbiHostServerCommandStructTypeCodeAgentKeyCompare         cxabi.CxAbiCommandStructTypeCode = 0x8201
	CxAbiHostServerCommandStructTypeCodeHostStateCreate         cxabi.CxAbiCommandStructTypeCode = 0x0202
	CxAbiHostServerCommandStructTypeCodeHostStateRemove         cxabi.CxAbiCommandStructTypeCode = 0x0203
	CxAbiHostServerCommandStructTypeCodeCxIrRunStart            cxabi.CxAbiCommandStructTypeCode = 0x8204
	CxAbiHostServerCommandStructTypeCodeCxIrRunExitCodeRead     cxabi.CxAbiCommandStructTypeCode = 0x0205
	CxAbiHostServerCommandStructTypeCodeCxIrRunPrintedBytesRead cxabi.CxAbiCommandStructTypeCode = 0x8206
	CxAbiHostServerCommandStructTypeCodeCxIrRunStop             cxabi.CxAbiCommandStructTypeCode = 0x0207
)

// The offsets of the fields of each command, and of the bytes after them.
const (
	CxAbiHostServerAgentKeyCompareByteCountOffset                 = 16
	CxAbiHostServerAgentKeyCompareBytesOffset                     = 24
	CxAbiHostServerHostStateCreateRandomSeedOffset                = 16
	CxAbiHostServerHostStateCreateClockWallStartNanosecondsOffset = 24
	CxAbiHostServerHostStateCreateHostStateGidOffset              = 32
	CxAbiHostServerHostStateRemoveHostStateGidOffset              = 16
	CxAbiHostServerCxIrRunStartHostStateGidOffset                 = 16
	CxAbiHostServerCxIrRunStartCxSourceByteCountOffset            = 24
	CxAbiHostServerCxIrRunStartBytesOffset                        = 32
	CxAbiHostServerCxIrRunExitCodeReadHostStateGidOffset          = 16
	CxAbiHostServerCxIrRunExitCodeReadExitCodeOffset              = 24
	CxAbiHostServerCxIrRunPrintedBytesReadHostStateGidOffset      = 16
	CxAbiHostServerCxIrRunPrintedBytesReadPrintedPositionOffset   = 24
	CxAbiHostServerCxIrRunPrintedBytesReadByteCountOffset         = 32
	CxAbiHostServerCxIrRunPrintedBytesReadByteCountReadOffset     = 40
	CxAbiHostServerCxIrRunPrintedBytesReadBytesOffset             = 48
	CxAbiHostServerCxIrRunStopHostStateGidOffset                  = 16
)

// CxAbiHostServerCommandStructDefinitionTable is every command of cx-abi-host-server in
// number order, see docs/CxAbiHostServer.md. Read only.
var CxAbiHostServerCommandStructDefinitionTable = [...]cxabi.CxAbiCommandStructDefinition{
	{CxAbiCommandStructDefinitionTypeCode: 0x8201, CxAbiCommandStructDefinitionNameText: "agent-key_compare", CxAbiCommandStructDefinitionInputFieldNames: []cxabi.CxAbiCommandStructFieldNameText{"byte_count"}, CxAbiCommandStructDefinitionOutputFieldNames: nil, CxAbiCommandStructDefinitionVariableBytesDirection: cxabi.CxAbiCommandStructVariableBytesDirectionInput},
	{CxAbiCommandStructDefinitionTypeCode: 0x0202, CxAbiCommandStructDefinitionNameText: "host-state_create", CxAbiCommandStructDefinitionInputFieldNames: []cxabi.CxAbiCommandStructFieldNameText{"random_seed", "clock_wall_start_nanoseconds"}, CxAbiCommandStructDefinitionOutputFieldNames: []cxabi.CxAbiCommandStructFieldNameText{"host_state_gid"}, CxAbiCommandStructDefinitionVariableBytesDirection: cxabi.CxAbiCommandStructVariableBytesDirectionNone},
	{CxAbiCommandStructDefinitionTypeCode: 0x0203, CxAbiCommandStructDefinitionNameText: "host-state_remove", CxAbiCommandStructDefinitionInputFieldNames: []cxabi.CxAbiCommandStructFieldNameText{"host_state_gid"}, CxAbiCommandStructDefinitionOutputFieldNames: nil, CxAbiCommandStructDefinitionVariableBytesDirection: cxabi.CxAbiCommandStructVariableBytesDirectionNone},
	{CxAbiCommandStructDefinitionTypeCode: 0x8204, CxAbiCommandStructDefinitionNameText: "cx-ir-run_start", CxAbiCommandStructDefinitionInputFieldNames: []cxabi.CxAbiCommandStructFieldNameText{"host_state_gid", "cx_source_byte_count"}, CxAbiCommandStructDefinitionOutputFieldNames: nil, CxAbiCommandStructDefinitionVariableBytesDirection: cxabi.CxAbiCommandStructVariableBytesDirectionInput},
	{CxAbiCommandStructDefinitionTypeCode: 0x0205, CxAbiCommandStructDefinitionNameText: "cx-ir-run_exit-code-read", CxAbiCommandStructDefinitionInputFieldNames: []cxabi.CxAbiCommandStructFieldNameText{"host_state_gid"}, CxAbiCommandStructDefinitionOutputFieldNames: []cxabi.CxAbiCommandStructFieldNameText{"exit_code"}, CxAbiCommandStructDefinitionVariableBytesDirection: cxabi.CxAbiCommandStructVariableBytesDirectionNone},
	{CxAbiCommandStructDefinitionTypeCode: 0x8206, CxAbiCommandStructDefinitionNameText: "cx-ir-run_printed-bytes-read", CxAbiCommandStructDefinitionInputFieldNames: []cxabi.CxAbiCommandStructFieldNameText{"host_state_gid", "printed_position", "byte_count"}, CxAbiCommandStructDefinitionOutputFieldNames: []cxabi.CxAbiCommandStructFieldNameText{"byte_count_read"}, CxAbiCommandStructDefinitionVariableBytesDirection: cxabi.CxAbiCommandStructVariableBytesDirectionOutput},
	{CxAbiCommandStructDefinitionTypeCode: 0x0207, CxAbiCommandStructDefinitionNameText: "cx-ir-run_stop", CxAbiCommandStructDefinitionInputFieldNames: []cxabi.CxAbiCommandStructFieldNameText{"host_state_gid"}, CxAbiCommandStructDefinitionOutputFieldNames: nil, CxAbiCommandStructDefinitionVariableBytesDirection: cxabi.CxAbiCommandStructVariableBytesDirectionNone},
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
