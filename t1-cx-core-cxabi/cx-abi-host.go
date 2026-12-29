package cxabi

// CxAbiHost executes the commands of one program. It is the only boundary
// between a program and what runs its commands, so the operating system, files in
// memory and an output file are each a CxAbiHost.
type CxAbiHost interface {
	// CxAbiHostCommandExecuteFon reads the inputs of command and writes its outputs and
	// error. bufferMemory is the memory of all buffers, or token_memory for a
	// command of the LLM. False ends the program.
	CxAbiHostCommandExecuteFon(command CxAbiCommandStructBytes, bufferMemory []byte) bool
}
