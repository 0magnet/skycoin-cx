package output

// CxIrRunOutputMode is how the prints of a run reach the terminal, chosen once before
// the run.
type CxIrRunOutputMode uint8

const (
	// CxIrRunOutputModeBatch writes the output when the buffer fills, at an explicit
	// flush and at the end of the run. The program decides when else.
	CxIrRunOutputModeBatch CxIrRunOutputMode = iota
	// CxIrRunOutputModeInstant writes every print as it happens.
	CxIrRunOutputModeInstant
	// CxIrRunOutputModeThread queues every print in a ring that a second thread writes,
	// so a print does not wait for the terminal.
	CxIrRunOutputModeThread
	// CxIrRunOutputModeCount is one past the last mode.
	CxIrRunOutputModeCount
)

// CxIrRunOutputModeByNameFindFof returns the mode named modeNameRequested.
func CxIrRunOutputModeByNameFindFof(modeNameRequested CxIrRunOutputModeName) (CxIrRunOutputMode, bool) {
	for mode, modeName := range CxIrRunOutputModeNames {
		if modeName == modeNameRequested {
			return CxIrRunOutputMode(mode), true
		}
	}
	return CxIrRunOutputModeBatch, false
}
