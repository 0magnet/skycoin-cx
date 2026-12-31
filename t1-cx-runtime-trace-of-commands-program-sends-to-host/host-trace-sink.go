package hosttrace

// HostTraceSink receives the entries of a traced run in the order they end.
type HostTraceSink interface {
	HostTraceHostCommandWriteFon(entry *HostTraceHostCommand)
	HostTraceOsCommandWriteFon(run *HostTraceOsCommand)
}
