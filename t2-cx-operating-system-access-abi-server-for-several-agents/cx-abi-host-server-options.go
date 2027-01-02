package cxabihostserver

// CxAbiHostServerMemoryReturnDelayMilliseconds is how long no program runs before the server gives
// the memory of its runs back to the operating system. Two returns are at least this far apart.
const CxAbiHostServerMemoryReturnDelayMilliseconds = 1024

// The options that a 0 stands for.
const (
	CxAbiHostServerCommandStructByteCountMaximumDefault = 1 << 20
	CxAbiHostServerPrintedByteCountMaximumDefault       = 1 << 20
)

// CxAbiHostServerOptions is what the caller gives a server.
type CxAbiHostServerOptions struct {
	// CxAbiHostServerOptionsAgentKeys has one key for each agent that may connect.
	CxAbiHostServerOptionsAgentKeys []CxAbiHostServerAgentKey
	// CxAbiHostServerOptionsHostStateCountMaximum is the most environments of all agents together.
	CxAbiHostServerOptionsHostStateCountMaximum int
	// CxAbiHostServerOptionsCommandStructByteCountMaximum is the largest struct an agent may send
	// or ask for, CxAbiHostServerOptionsPrintedByteCountMaximum the most that one run may print.
	CxAbiHostServerOptionsCommandStructByteCountMaximum int
	CxAbiHostServerOptionsPrintedByteCountMaximum       int
	// CxAbiHostServerOptionsCxIrRunExecute compiles and runs CX source and returns its exit
	// code. The server calls it for several environments at once.
	CxAbiHostServerOptionsCxIrRunExecute func(CxAbiHostServerCxIrRunInput) int
}
