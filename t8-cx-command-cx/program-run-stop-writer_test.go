package cx

import (
	"bytes"
	"context"
	"time"
)

// programRunStopWriter keeps the output of a run and stops the run some time
// after its first line, when the run is past the line and computes.
type programRunStopWriter struct {
	programRunStopWriterOutput bytes.Buffer
	programRunStopWriterStop   context.CancelFunc
}

func (writer *programRunStopWriter) Write(output []byte) (int, error) {
	if bytes.IndexByte(output, '\n') >= 0 {
		time.AfterFunc(50*time.Millisecond, writer.programRunStopWriterStop)
	}
	return writer.programRunStopWriterOutput.Write(output)
}
