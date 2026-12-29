package hostabi

// CommandError is the error field of a command. The numbers are fixed for
// life. A file command also gives the FileErrorCode numbers from 1001 on.
type CommandError int64

const (
	CommandErrorNone CommandError = 0
	// CommandErrorRingFull is a command larger than the free part of the ring.
	CommandErrorRingFull CommandError = 1
	// CommandErrorRange is a negative size or time, or a start and count outside the
	// buffer or the bytes passed.
	CommandErrorRange                 CommandError = 2
	CommandErrorStringInvalid         CommandError = 3
	CommandErrorStringTableFull       CommandError = 4
	CommandErrorBufferInvalid         CommandError = 5
	CommandErrorBufferTableFull       CommandError = 6
	CommandErrorBufferMemoryFull      CommandError = 7
	CommandErrorReferenceCountMaximum CommandError = 8
	// CommandErrorUnsupported is a command the host of the run does not answer.
	CommandErrorUnsupported   CommandError = 9
	CommandErrorFileInvalid   CommandError = 10
	CommandErrorFileTableFull CommandError = 11
	// CommandErrorFileAccess is a read of a file opened to write, or a write to
	// one opened to read.
	CommandErrorFileAccess CommandError = 12
)

// The errors of the host ABIs of the LLM, docs/CxHostAbiLlm.md. The last two end the
// run at decode_tokens-read, see CommandErrorRunEnds.
const (
	CommandErrorContextInvalid  CommandError = 13
	CommandErrorTokenMemoryFull CommandError = 14
	// CommandErrorDecodeInvalid is a gid of no decode, or of a removed one.
	CommandErrorDecodeInvalid        CommandError = 15
	CommandErrorDecodeQueueFull      CommandError = 16
	CommandErrorDecodeContextTooLong CommandError = 17
	// CommandErrorDecodeRequestInvalid is a request that the LLM can never answer,
	// such as a number that is no token of it.
	CommandErrorDecodeRequestInvalid CommandError = 18
)

// CommandErrorRunEnds reports whether the error ends the run like a runtime error.
func (commandError CommandError) CommandErrorRunEnds() bool {
	return commandError == CommandErrorDecodeContextTooLong || commandError == CommandErrorDecodeRequestInvalid
}
