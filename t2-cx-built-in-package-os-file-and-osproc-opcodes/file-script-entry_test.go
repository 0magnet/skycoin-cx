package fileopcodes

import (
	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-runtime-commands-program-sends-to-host"
)

// fileScriptEntry is one step as it ran, with the handles numbered by the
// step that opened them.
type fileScriptEntry struct {
	fileScriptEntryCommand hostcommand.HostCommand
	fileScriptEntryResult  hostcommand.HostCommandResult
}
