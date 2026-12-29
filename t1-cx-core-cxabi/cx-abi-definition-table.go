package cxabi

// CxAbiDefinitionTable is every host ABI in the order of their command numbers. Run
// make generate-hostabi after a change. Read only.
var CxAbiDefinitionTable = [...]CxAbiDefinition{
	{"cx-host-abi", "", CxAbiCommandStructDefinitionCxHostAbiTable[:]},
	{"cx-host-abi-llm-context", "LlmContext", cxAbiCommandStructDefinitionLlmContextTable[:]},
	{"cx-host-abi-llm-asynchronous", "LlmAsynchronous", cxAbiCommandStructDefinitionLlmAsynchronousTable[:]},
}

// cxAbiCommandStructDefinitionLlmContextTable is every command of cx-host-abi-llm-context,
// docs/CxHostAbiLlm.md. Read only.
var cxAbiCommandStructDefinitionLlmContextTable = [...]CxAbiCommandStructDefinition{
	{0x0101, "context_create", []CxAbiCommandStructFieldNameText{"token_count"}, []CxAbiCommandStructFieldNameText{"context_gid", "token_address"}, CxAbiCommandStructVariableBytesDirectionNone},
	{0x0102, "context_remove", []CxAbiCommandStructFieldNameText{"context_gid"}, nil, CxAbiCommandStructVariableBytesDirectionNone},
}

// cxAbiCommandStructDefinitionLlmAsynchronousTable is every command of
// cx-host-abi-llm-asynchronous, docs/CxHostAbiLlm.md. Read only.
var cxAbiCommandStructDefinitionLlmAsynchronousTable = [...]CxAbiCommandStructDefinition{
	{0x0111, "decode-queue_context-add", []CxAbiCommandStructFieldNameText{"context_gid"}, []CxAbiCommandStructFieldNameText{"decode_gid"}, CxAbiCommandStructVariableBytesDirectionNone},
	{0x0112, "decode_tokens-read", []CxAbiCommandStructFieldNameText{"decode_gid"}, []CxAbiCommandStructFieldNameText{"token_count", "token_address"}, CxAbiCommandStructVariableBytesDirectionNone},
	{0x0113, "decode-queue_context-remove", []CxAbiCommandStructFieldNameText{"decode_gid"}, nil, CxAbiCommandStructVariableBytesDirectionNone},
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
