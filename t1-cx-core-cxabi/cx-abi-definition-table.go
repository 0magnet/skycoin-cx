package cxabi

// CxAbiDefinitionTable is every host ABI in the order of their command numbers. Run
// make generate-hostabi after a change. Read only.
var CxAbiDefinitionTable = [...]CxAbiDefinition{
	{"cx-host-abi", CxAbiCommandStructDefinitionCxHostAbiTable[:]},
	{"cx-host-abi-llm-context", cxAbiCommandStructDefinitionLlmContextTable[:]},
	{"cx-host-abi-llm-asynchronous", cxAbiCommandStructDefinitionLlmAsynchronousTable[:]},
}

// cxAbiCommandStructDefinitionLlmContextTable is every command of cx-host-abi-llm-context,
// docs/CxHostAbiLlm.md. Read only.
var cxAbiCommandStructDefinitionLlmContextTable = [...]CxAbiCommandStructDefinition{
	{0x0101, "llm-context_create", []CxAbiCommandStructFieldNameText{"input_llm_context_token_count"}, []CxAbiCommandStructFieldNameText{"output_llm_context_gid", "output_llm_context_first_token_offset_from_token_memory_start"}, ""},
	{0x0102, "llm-context_remove", []CxAbiCommandStructFieldNameText{"input_llm_context_gid"}, nil, ""},
}

// cxAbiCommandStructDefinitionLlmAsynchronousTable is every command of
// cx-host-abi-llm-asynchronous, docs/CxHostAbiLlm.md. Read only.
var cxAbiCommandStructDefinitionLlmAsynchronousTable = [...]CxAbiCommandStructDefinition{
	{0x0111, "llm-decode-queue_add-llm-context", []CxAbiCommandStructFieldNameText{"input_llm_context_gid"}, []CxAbiCommandStructFieldNameText{"output_llm_decode_gid"}, ""},
	{0x0112, "llm-decode_read-decoded-tokens", []CxAbiCommandStructFieldNameText{"input_llm_decode_gid"}, []CxAbiCommandStructFieldNameText{"output_llm_decoded_token_count", "output_llm_decoded_first_token_offset_from_token_memory_start"}, ""},
	{0x0113, "llm-decode-queue_remove-llm-decode", []CxAbiCommandStructFieldNameText{"input_llm_decode_gid"}, nil, ""},
}

// CxAbiCommandStructDefinitionFindFof returns the row of commandType, nil for an unknown one.
func CxAbiCommandStructDefinitionFindFof(commandType CxAbiCommandStructTypeCode) *CxAbiCommandStructDefinition {
	for _, commandAbi := range CxAbiDefinitionTable {
		for index := range commandAbi.CxAbiDefinitionCommandStructDefinitions {
			if commandAbi.CxAbiDefinitionCommandStructDefinitions[index].CxAbiCommandStructDefinitionTypeCode == commandType {
				return &commandAbi.CxAbiDefinitionCommandStructDefinitions[index]
			}
		}
	}
	return nil
}
