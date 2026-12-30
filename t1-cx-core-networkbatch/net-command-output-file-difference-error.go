package networkbatch

// NetCommandOutputFileDifferenceError is the runtime error of an update the replay
// record does not hold, or one that names a socket the program did not
// open. The program then differs from the recorded one. vm.CxIrRunStopDescriptions
// holds the same text.
type NetCommandOutputFileDifferenceError struct{}

func (NetCommandOutputFileDifferenceError) Error() string {
	return "the net replay record has no such update, or one of its entries names a socket the program did not open"
}

// RuntimeErrorReplayDifference makes it an ast.RuntimeReplayDifference.
func (NetCommandOutputFileDifferenceError) RuntimeErrorReplayDifference() {}
