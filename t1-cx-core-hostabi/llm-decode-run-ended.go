package hostabi

// LlmDecodeRunEnded is the runtime error of a run that an error of a decode ends.
// vm.StopDescriptions holds the same texts.
type LlmDecodeRunEnded CommandError

func (runEnded LlmDecodeRunEnded) Error() string {
	if CommandError(runEnded) == CommandErrorDecodeContextTooLong {
		return "the context of a decode is too long for the LLM"
	}
	return "the request of a decode is not valid"
}
