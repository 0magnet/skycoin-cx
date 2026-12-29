package cxabi

// CxAbiHostAnswerFileDifferenceError is the runtime error of a program its CxAbiHost ended,
// such as a replay whose record differs. vm.StopDescriptions holds this text.
type CxAbiHostAnswerFileDifferenceError struct{}

func (CxAbiHostAnswerFileDifferenceError) Error() string {
	return "the program differs from the host ABI record it replays"
}

// RuntimeErrorReplayDifference makes it an ast.RuntimeReplayDifference.
func (CxAbiHostAnswerFileDifferenceError) RuntimeErrorReplayDifference() {}
