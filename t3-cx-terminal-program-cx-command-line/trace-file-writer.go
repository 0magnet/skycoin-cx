package cx

import (
	"fmt"
	"os"

	hostpath "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-validated-host-paths"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	hosttrace "github.com/skycoin/skycoin-cx/t1-cx-runtime-trace-of-commands-program-sends-to-host"
)

// traceFileWriter writes the entries of a traced run to a file in the text
// form of hosttrace, one write per line, so the file may be opened for
// appending by another program of the run. It keeps the first write error
// and writes nothing after it.
type traceFileWriter struct {
	traceFileWriterFile     *os.File
	traceFileWriterSequence uint64
	traceFileWriterLine     []byte
	traceFileWriterError    error
}

func (writer *traceFileWriter) lineWrite() {
	if writer.traceFileWriterError == nil {
		_, writer.traceFileWriterError = writer.traceFileWriterFile.Write(writer.traceFileWriterLine)
	}
}

func (writer *traceFileWriter) HostTraceHostCommandWriteFon(entry *hosttrace.HostTraceHostCommand) {
	writer.traceFileWriterSequence++
	writer.traceFileWriterLine = hostTraceHostCommandTextAppend(writer.traceFileWriterLine[:0], writer.traceFileWriterSequence, entry)
	writer.lineWrite()
}

func (writer *traceFileWriter) HostTraceOsCommandWriteFon(run *hosttrace.HostTraceOsCommand) {
	writer.traceFileWriterSequence++
	writer.traceFileWriterLine = hostTraceOsCommandTextAppend(writer.traceFileWriterLine[:0], writer.traceFileWriterSequence, run)
	writer.lineWrite()
}

// traceStart traces the host commands and osproc runs of prgrm to the file
// that --trace names in traceText, when it is not empty. Without --trace
// nothing is wrapped, so the run is the same as before tracing existed.
func traceStart(prgrm *ast.CXProgram, traceText string) (stop func(), problem string) {
	if traceText == "" {
		return func() {}, ""
	}
	traceFile, err := hostpath.HostTraceFileNew(traceText)
	if err != nil {
		return nil, fmt.Sprintf("cannot open the --trace file: %v", err)
	}
	file, err := os.OpenFile(traceFile.HostPathTextReadFof(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, fmt.Sprintf("cannot open the --trace file: %v", err)
	}
	writer := &traceFileWriter{traceFileWriterFile: file}
	if status, err := file.Stat(); err == nil && status.Size() == 0 {
		writer.traceFileWriterLine = append(writer.traceFileWriterLine[:0], hostTraceTextHeader...)
		writer.lineWrite()
	}
	prgrm.ProgramRun.CxIrRunHostCommandExecutor = hosttrace.HostTraceCommandExecutorMakeFof(prgrm.ProgramHostProviderOf(), writer)
	prgrm.ProgramRun.CxIrRunOsprocTraceSink = writer
	return func() {
		prgrm.ProgramRun.CxIrRunOsprocTraceSink = nil
		if err := file.Close(); err != nil && writer.traceFileWriterError == nil {
			writer.traceFileWriterError = err
		}
		if writer.traceFileWriterError == nil {
			return
		}
		if _, err := fmt.Fprintf(prgrm.ProgramStderrWriterOf(), "cannot write the --trace file: %v\n", writer.traceFileWriterError); err != nil {
			return
		}
	}, ""
}
