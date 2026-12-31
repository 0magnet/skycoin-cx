// Package output writes the output of a vm run to the terminal in one of
// the output modes of decision D142. The machine appends every print to its
// own buffer, and a CxIrRunOutputWriter takes that buffer at each hand off and flush. It
// uses only the standard library.
package output

import "io"

// CxIrRunOutputModeNames are the names --output-mode takes, by CxIrRunOutputMode.
var CxIrRunOutputModeNames = [CxIrRunOutputModeCount]CxIrRunOutputModeName{"batch", "instant", "thread"}

// writerWrite writes bytes now.
func writerWrite(writer *CxIrRunOutputWriter, bytes []byte) {
	outWrite(writer.cxIrRunOutputWriterOut, bytes)
}

// outWrite writes bytes to out. A failed write is dropped, as cx drops a
// failed write to stdout.
func outWrite(out io.Writer, bytes []byte) {
	if len(bytes) == 0 {
		return
	}
	if _, err := out.Write(bytes); err != nil {
		return
	}
}

func writerQueue(writer *CxIrRunOutputWriter, bytes []byte) {
	writer.cxIrRunOutputWriterRing.ringPush(bytes)
}

func writerQueueFlush(writer *CxIrRunOutputWriter, bytes []byte) {
	writer.cxIrRunOutputWriterRing.ringPush(bytes)
	writer.cxIrRunOutputWriterRing.ringFlush()
}
