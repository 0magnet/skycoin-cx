package ir

// CxIrSourceLine maps the instructions from CxIrSourceLineProgramCounter up to the next Line of the same
// function to a source line. CxIrSourceLineFile indexes CxIrImageFileNames, and
// CxIrSourceLineSourceIndex is the line in that file, counted from 1.
type CxIrSourceLine struct {
	CxIrSourceLineProgramCounter uint32
	CxIrSourceLineFile           uint32
	CxIrSourceLineSourceIndex    uint32
}

// CxIrSourceLineAtProgramCounterReadFof returns the line of pc in function, false when it has none.
func CxIrSourceLineAtProgramCounterReadFof(image *CxIrImage, function uint32, pc uint32) (CxIrSourceLine, bool) {
	fn := &image.CxIrImageFunctions[function]
	lines := image.CxIrImageLines[fn.CxIrFunctionLineFirst : fn.CxIrFunctionLineFirst+fn.CxIrFunctionLineCount]
	found := false
	var line CxIrSourceLine
	for i := range lines {
		if lines[i].CxIrSourceLineProgramCounter > pc {
			break
		}
		line = lines[i]
		found = true
	}
	return line, found
}
