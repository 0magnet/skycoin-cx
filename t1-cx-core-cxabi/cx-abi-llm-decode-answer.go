package cxabi

// CxAbiLlmDecodeAnswer is what a decode ended with, the tokens of the LLM or an error for
// which CxAbiCommandStructErrorCodeRunEndCheckFof is true.
type CxAbiLlmDecodeAnswer struct {
	CxAbiLlmDecodeAnswerTokens    []int32
	CxAbiLlmDecodeAnswerErrorCode CxAbiCommandStructErrorCode
}
