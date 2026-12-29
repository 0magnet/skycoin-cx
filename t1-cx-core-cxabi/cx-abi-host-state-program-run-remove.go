package cxabi

// CxAbiHostStateProgramRunRemoveFon closes the open files of the last run and removes its
// strings and buffers. The next run starts with the files, clocks and random numbers.
func (state *CxAbiHostState) CxAbiHostStateProgramRunRemoveFon() {
	for _, file := range state.cxAbiHostStateFiles.cxAbiFileMngFiles {
		if file.cxAbiFileAccess != 0 {
			state.CxAbiHostStateFileSystem.CxAbiHostFileSystemFileCloseFon(file.cxAbiFileResource)
		}
	}
	state.cxAbiHostStateStrings, state.cxAbiHostStateBuffers, state.cxAbiHostStateFiles = CxAbiStringMng{}, CxAbiBufferMng{}, CxAbiFileMng{}
	state.CxAbiHostStateProgramRunState = nil
}
