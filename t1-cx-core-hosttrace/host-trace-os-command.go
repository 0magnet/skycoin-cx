package hosttrace

// HostTraceOsCommand is one osproc run of a traced run. Its slices are valid
// only during HostTraceSink.HostTraceOsCommandWriteFon.
type HostTraceOsCommand struct {
	HostTraceOsCommandStartNano    int64
	HostTraceOsCommandDurationNano int64
	HostTraceOsCommandLineBytes    []byte
	HostTraceOsCommandDirectory    []byte
	// HostTraceOsCommandErrorCode is the osproc.RUN code, 0 when the command ran.
	HostTraceOsCommandErrorCode int32
	HostTraceOsCommandExitCode  int32
	// HostTraceOsCommandOutputBytes is the standard output, or both outputs for
	// osproc.CommandWithJoinedOutputExecuteFon, which joins them.
	HostTraceOsCommandOutputBytes        []byte
	HostTraceOsCommandStandardErrorBytes []byte
}
