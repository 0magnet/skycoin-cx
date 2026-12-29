package cxabi

// CxAbiLlmDecodeRunEndError is the runtime error of a run that an error of a decode ends.
// vm.CxIrRunStopDescriptions holds the same texts.
type CxAbiLlmDecodeRunEndError CxAbiCommandStructErrorCode

func (runEnded CxAbiLlmDecodeRunEndError) Error() string {
	if CxAbiCommandStructErrorCode(runEnded) == CxAbiCommandStructErrorCodeLlmDecodeContextTooLong {
		return "the context of a decode is too long for the LLM"
	}
	return "the request of a decode is not valid"
}
