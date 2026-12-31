package terminal

import (
	"bufio"
)

// CxIrRunTerminalState is the terminal library of one program: its arguments, its
// standard input and its screen. The zero value has no arguments, reads the
// standard input of the process and draws on CharacterScreenStdout.
type CxIrRunTerminalState struct {
	terminalArgs   [][]byte
	terminalInput  *bufio.Reader
	terminalScreen CharacterScreen
	// terminalScreenHost is terminalScreen when a host gave it.
	terminalScreenHost CharacterScreen
	// terminalScreenInput holds the input bytes ScreenKeyRead has not decoded.
	terminalScreenInput []byte
}

// terminalScreenOf returns the screen ScreenSet gave, CharacterScreenStdout before.
func (state *CxIrRunTerminalState) terminalScreenOf() CharacterScreen {
	if state.terminalScreen == nil {
		return CharacterScreenStdout{}
	}
	return state.terminalScreen
}
