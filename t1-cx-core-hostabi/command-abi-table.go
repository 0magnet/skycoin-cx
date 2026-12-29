package hostabi

// CommandAbiTable is every host ABI in the order of their command numbers. Run
// make generate-hostabi after a change. Read only.
var CommandAbiTable = [...]CommandAbi{
	{"cx-host-abi", "", CommandDefinitionTable[:]},
	{"cx-host-abi-llm-context", "LlmContext", commandDefinitionLlmContextTable[:]},
	{"cx-host-abi-llm-asynchronous", "LlmAsynchronous", commandDefinitionLlmAsynchronousTable[:]},
}

// commandDefinitionLlmContextTable is every command of cx-host-abi-llm-context,
// docs/CxHostAbiLlm.md. Read only.
var commandDefinitionLlmContextTable = [...]CommandDefinition{
	{0x0101, "context_create", []CommandFieldName{"token_count"}, []CommandFieldName{"context_gid", "token_address"}, CommandBytesNone},
	{0x0102, "context_remove", []CommandFieldName{"context_gid"}, nil, CommandBytesNone},
}

// commandDefinitionLlmAsynchronousTable is every command of
// cx-host-abi-llm-asynchronous, docs/CxHostAbiLlm.md. Read only.
var commandDefinitionLlmAsynchronousTable = [...]CommandDefinition{
	{0x0111, "decode-queue_context-add", []CommandFieldName{"context_gid"}, []CommandFieldName{"decode_gid"}, CommandBytesNone},
	{0x0112, "decode_tokens-read", []CommandFieldName{"decode_gid"}, []CommandFieldName{"token_count", "token_address"}, CommandBytesNone},
	{0x0113, "decode-queue_context-remove", []CommandFieldName{"decode_gid"}, nil, CommandBytesNone},
}

// CommandDefinitionOf returns the row of commandType, nil for an unknown one.
func CommandDefinitionOf(commandType CommandType) *CommandDefinition {
	for _, commandAbi := range CommandAbiTable {
		for index := range commandAbi.CommandAbiDefinitions {
			if commandAbi.CommandAbiDefinitions[index].CommandDefinitionType == commandType {
				return &commandAbi.CommandAbiDefinitions[index]
			}
		}
	}
	return nil
}
