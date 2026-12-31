package cx

import sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"

// programRunFileCounted is an open file of a programRunFileCounter.
type programRunFileCounted struct {
	sandbox.HostOpenFile
	programRunFileCountedOwner *programRunFileCounter
}

func (file *programRunFileCounted) Close() error {
	file.programRunFileCountedOwner.programRunFileCounterOpen.Add(-1)
	return file.HostOpenFile.Close()
}
