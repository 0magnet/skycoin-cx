package cxabi

// CxAbiLlmDecodeOutput is what a decode ended with, the tokens of the LLM or an error for
// which CxAbiCommandStructErrorCodeRunEndCheckFof is true.
type CxAbiLlmDecodeOutput struct {
	CxAbiLlmDecodeOutputTokens    []int32
	CxAbiLlmDecodeOutputErrorCode CxAbiCommandStructErrorCode
}
