package output

import "io"

// CxIrRunOutputWriter writes the output of one run. Its hand off and flush are bound to
// the mode when it is made, so no call tests the mode.
type CxIrRunOutputWriter struct {
	cxIrRunOutputWriterOut        io.Writer
	cxIrRunOutputWriterRing       *ring
	cxIrRunOutputWriterBytesWrite func(writer *CxIrRunOutputWriter, bytes []byte)
	cxIrRunOutputWriterFlush      func(writer *CxIrRunOutputWriter, bytes []byte)
}

// CxIrRunOutputWriterMakeFon returns a writer of out in mode. CxIrRunOutputModeThread starts the writing
// thread, and a build with one thread writes as CxIrRunOutputModeInstant instead, see
// ThreadAvailable.
func CxIrRunOutputWriterMakeFon(out io.Writer, mode CxIrRunOutputMode) *CxIrRunOutputWriter {
	writer := &CxIrRunOutputWriter{cxIrRunOutputWriterOut: out, cxIrRunOutputWriterBytesWrite: writerWrite, cxIrRunOutputWriterFlush: writerWrite}
	if mode == CxIrRunOutputModeThread && ThreadAvailable {
		writer.cxIrRunOutputWriterRing = ringStart(out)
		writer.cxIrRunOutputWriterBytesWrite = writerQueue
		writer.cxIrRunOutputWriterFlush = writerQueueFlush
	}
	return writer
}

// CxIrRunOutputWriterBytesWriteFon takes the bytes of the prints since the last hand off.
func (writer *CxIrRunOutputWriter) CxIrRunOutputWriterBytesWriteFon(bytes []byte) {
	writer.cxIrRunOutputWriterBytesWrite(writer, bytes)
}

// CxIrRunOutputWriterFlushFon takes the remaining bytes and returns once every byte taken
// so far is written.
func (writer *CxIrRunOutputWriter) CxIrRunOutputWriterFlushFon(bytes []byte) {
	writer.cxIrRunOutputWriterFlush(writer, bytes)
}
