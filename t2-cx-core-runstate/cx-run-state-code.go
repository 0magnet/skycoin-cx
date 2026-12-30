package runstate

// CxRunStateCode says what a run does at a moment, see docs/RunState.md. The
// number of a name never changes. The numbers left out belong to planned names.
type CxRunStateCode uint32

const (
	// CxRunStateCodeNotStarted is a program whose first instruction has not run.
	CxRunStateCodeNotStarted CxRunStateCode = 0
	// CxRunStateCodeInstructionsExecute is the normal case, the loop runs.
	CxRunStateCodeInstructionsExecute CxRunStateCode = 1
	// CxRunStateCodeHostCommandExecute is a function of the host that works for the run.
	CxRunStateCodeHostCommandExecute CxRunStateCode = 2
	CxRunStateCodeHeapCollect        CxRunStateCode = 3
	CxRunStateCodeImageCompile       CxRunStateCode = 4
	// CxRunStateCodeHostAnswerWait is a wait for the network or a process.
	CxRunStateCodeHostAnswerWait CxRunStateCode = 5
	// CxRunStateCodeTimeWait is a wait until the clock reaches a time.
	CxRunStateCodeTimeWait CxRunStateCode = 6
	// CxRunStateCodeInputWait is a wait for a line of the input.
	CxRunStateCodeInputWait       CxRunStateCode = 7
	CxRunStateCodeScreenFrameWait CxRunStateCode = 8
	// CxRunStateCodeOutputRoomWait is a full output buffer that the caller empties.
	CxRunStateCodeOutputRoomWait CxRunStateCode = 9
	// CxRunStateCodeOutputWrittenWait is a wait until the last byte is written.
	CxRunStateCodeOutputWrittenWait CxRunStateCode = 10
	// CxRunStateCodeNextStepsWait is a turn of the old loop that has ended, RunCompiled
	// with a number of steps. The caller gives the next one.
	CxRunStateCodeNextStepsWait CxRunStateCode = 12
	// CxRunStateCodeImageEndWait is an image of sys/cxir that runs for the program.
	CxRunStateCodeImageEndWait CxRunStateCode = 13
	// CxRunStateCodeLibraryOfOtherRunWait is a wait for another run that uses a library
	// with one state for the process.
	CxRunStateCodeLibraryOfOtherRunWait CxRunStateCode = 14
	// CxRunStateCodeTestFailureReport is a failed test that the caller prints.
	CxRunStateCodeTestFailureReport CxRunStateCode = 17
	// A run in one of the ended states never goes on.
	CxRunStateCodeEndedReturn           CxRunStateCode = 18
	CxRunStateCodeEndedExit             CxRunStateCode = 19
	CxRunStateCodeEndedFault            CxRunStateCode = 20
	CxRunStateCodeEndedAssert           CxRunStateCode = 21
	CxRunStateCodeEndedStopRequest      CxRunStateCode = 22
	CxRunStateCodeEndedLimit            CxRunStateCode = 23
	CxRunStateCodeEndedReplayDifference CxRunStateCode = 24
	CxRunStateCodeEndedOpcodeRefused    CxRunStateCode = 25
	// CxRunStateCodeDecodeAnswerWait is a wait for the answer of an LLM.
	CxRunStateCodeDecodeAnswerWait CxRunStateCode = 26
	// CxRunStateCodeCount is one past the last code.
	CxRunStateCodeCount = 27
)

// CxRunStateCodeEnded reports whether code is an end of the run.
func (code CxRunStateCode) CxRunStateCodeEnded() bool {
	return code >= CxRunStateCodeEndedReturn && code <= CxRunStateCodeEndedOpcodeRefused
}
