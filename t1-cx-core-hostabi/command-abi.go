package hostabi

// CommandAbi is one host ABI. No host ABI uses a command of another one.
type CommandAbi struct {
	// CommandAbiNameText comes before the point in the name of an opcode.
	CommandAbiNameText string
	// CommandAbiGoPrefix comes before the Go names of the commands.
	CommandAbiGoPrefix    string
	CommandAbiDefinitions []CommandDefinition
}
