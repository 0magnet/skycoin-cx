package hostabi

// DecodeAnswer is what a decode ended with, the tokens of the LLM or an error for
// which CommandErrorRunEnds is true.
type DecodeAnswer struct {
	DecodeAnswerTokens []int32
	DecodeAnswerError  CommandError
}
