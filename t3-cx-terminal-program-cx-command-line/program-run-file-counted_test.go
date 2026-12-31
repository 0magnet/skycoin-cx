package cx

import "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-filetable"

// programRunFileCounted is an open file of a programRunFileCounter.
type programRunFileCounted struct {
	filetable.HostOpenFile
	programRunFileCountedOwner *programRunFileCounter
}

func (file *programRunFileCounted) Close() error {
	file.programRunFileCountedOwner.programRunFileCounterOpen.Add(-1)
	return file.HostOpenFile.Close()
}
