package cxabi

// CxAbiHostCommandOutputFileDifferenceError is the runtime error of a program its CxAbiHost ended,
// such as a replay whose output file differs. vm.CxIrRunStopDescriptions holds this text.
type CxAbiHostCommandOutputFileDifferenceError struct{}

func (CxAbiHostCommandOutputFileDifferenceError) Error() string {
	return "the program differs from the command output file it replays"
}

// RuntimeErrorReplayDifference makes it an ast.RuntimeReplayDifference.
func (CxAbiHostCommandOutputFileDifferenceError) RuntimeErrorReplayDifference() {}
