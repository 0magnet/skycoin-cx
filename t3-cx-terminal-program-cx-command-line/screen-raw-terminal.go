package cx

// TerminalOsScreen is the terminal of the process for the screen functions of the terminal
// library, which cx sets. The cores leave it out, as it needs golang.org/x/term.

import (
	"os"

	"golang.org/x/term"

	terminal "github.com/skycoin/skycoin-cx/t0-cx-runtime-program-terminal"
)

// TerminalOsScreen is the terminal of the process, standard output and standard
// input, which cx sets. Where standard output is no terminal, as in a pipe
// or under Node, it has no size and no raw mode, and its control sequences
// still reach standard output.
type TerminalOsScreen struct {
	terminalOsScreenState *term.State
	terminalOsScreenInput chan []byte
}

// TerminalOsScreenMake is the terminal of the process.
func TerminalOsScreenMake() *TerminalOsScreen {
	return &TerminalOsScreen{}
}

// ScreenSizeGet returns the size of the terminal of standard output.
func (backing *TerminalOsScreen) ScreenSizeGet() (int32, int32) {
	columns, rows, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return 0, 0
	}
	return int32(columns), int32(rows)
}

// ScreenWrite writes sequence to standard output, where the old loop
// writes its prints.
func (backing *TerminalOsScreen) ScreenWrite(sequence []byte) {
	terminal.ScreenStdoutWrite(sequence)
}

// ScreenRawSet puts standard input in raw mode, or back as it was. The first
// raw mode starts a reader of standard input, which ScreenInputRead drains.
func (backing *TerminalOsScreen) ScreenRawSet(raw bool) bool {
	descriptor := int(os.Stdin.Fd())
	if !raw {
		if backing.terminalOsScreenState == nil {
			return true
		}
		err := term.Restore(descriptor, backing.terminalOsScreenState)
		backing.terminalOsScreenState = nil
		return err == nil
	}
	if backing.terminalOsScreenState != nil {
		return true
	}
	state, err := term.MakeRaw(descriptor)
	if err != nil {
		return false
	}
	backing.terminalOsScreenState = state
	if backing.terminalOsScreenInput == nil {
		backing.terminalOsScreenInput = make(chan []byte, 64)
		go terminalOsScreenInputRun(backing.terminalOsScreenInput)
	}
	return true
}

// ScreenInputRead copies the bytes the reader of standard input has read
// into buffer, without waiting.
func (backing *TerminalOsScreen) ScreenInputRead(buffer []byte) int {
	select {
	case bytes := <-backing.terminalOsScreenInput:
		return copy(buffer, bytes)
	default:
		return 0
	}
}

// terminalOsScreenInputRun sends what standard input gives to input until it ends.
func terminalOsScreenInputRun(input chan []byte) {
	for {
		var buffer [64]byte
		count, err := os.Stdin.Read(buffer[:])
		if count > 0 {
			input <- append([]byte(nil), buffer[:count]...)
		}
		if err != nil {
			return
		}
	}
}
