package hosttrace

import (
	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-runtime-commands-program-sends-to-host"
)

// HostTraceHostCommand is one host command of a traced run. Its slices are valid
// only during HostTraceSink.HostTraceHostCommandWriteFon.
type HostTraceHostCommand struct {
	HostTraceHostCommandStartNano    int64
	HostTraceHostCommandDurationNano int64
	HostTraceHostCommandInput        *hostcommand.HostCommand
	HostTraceHostCommandResult       *hostcommand.HostCommandResult
	// HostTraceHostCommandPath is the program path of the command, or of the file a
	// command on an open file handle was opened with.
	HostTraceHostCommandPath []byte
	// HostTraceHostCommandWritten is set on the FileClose of a file the run created
	// or wrote. HostTraceHostCommandContentBefore then holds the content the file had
	// before it was opened, HostTraceHostCommandContentAfter the content at close,
	// and HostTraceHostCommandContentBeforeFound says whether it existed before.
	HostTraceHostCommandWritten            bool
	HostTraceHostCommandContentBeforeFound bool
	HostTraceHostCommandContentBefore      []byte
	HostTraceHostCommandContentAfter       []byte
}
