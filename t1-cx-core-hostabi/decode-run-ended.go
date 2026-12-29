package hostabi

// DecodeRunEnded is the runtime error of a run that an error of a decode ends.
// vm.StopDescriptions holds the same texts.
type DecodeRunEnded CommandError

func (runEnded DecodeRunEnded) Error() string {
	if CommandError(runEnded) == CommandErrorDecodeContextTooLong {
		return "the context of a decode is too long for the LLM"
	}
	return "the request of a decode is not valid"
}
