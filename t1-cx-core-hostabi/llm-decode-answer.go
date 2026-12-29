package hostabi

// LlmDecodeAnswer is what a decode ended with, the tokens of the LLM or an error for
// which CommandErrorRunEnds is true.
type LlmDecodeAnswer struct {
	LlmDecodeAnswerTokens []int32
	LlmDecodeAnswerError  CommandError
}
