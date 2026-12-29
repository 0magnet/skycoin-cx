package hostabi

// CommandType is the number of a command in its header. A number is fixed for
// life. The highest bit is set when the struct has a variable size.
type CommandType uint16

// commandTypeVariable is the bit of a command with a variable size.
const commandTypeVariable CommandType = 0x8000

// CommandTypeVariable reports whether commands of this type hold bytes.
func (commandType CommandType) CommandTypeVariable() bool {
	return commandType&commandTypeVariable != 0
}

// CommandTypeIndex returns the number without the variable size bit.
func (commandType CommandType) CommandTypeIndex() int {
	return int(commandType &^ commandTypeVariable)
}

// commandTypeLlmFirst is where the numbers of the host ABIs of the LLM start.
const commandTypeLlmFirst = 0x0100

// CommandTypeLlm reports whether the command works on token_memory.
func (commandType CommandType) CommandTypeLlm() bool {
	return commandType.CommandTypeIndex() >= commandTypeLlmFirst
}
