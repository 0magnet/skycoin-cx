package fileprovider

import (
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"
)

// HostCommandFileExecutorState is what the file library keeps for one program run, its
// open files and its file log. The old loop, vm and the provider of a program
// share one. The zero value is ready to use.
type HostCommandFileExecutorState struct {
	HostCommandFileExecutorStateTable sandbox.FileTable
	HostCommandFileExecutorStateLog   sandbox.FileAccessLog
}
