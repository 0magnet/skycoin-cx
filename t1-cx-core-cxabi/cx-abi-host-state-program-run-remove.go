package cxabi

// CxAbiHostStateProgramRunRemoveFon closes the open files of the last run and removes its
// strings and buffers. The next run starts with the files, clocks and random numbers.
func (state *CxAbiHostState) CxAbiHostStateProgramRunRemoveFon() {
	for _, file := range state.cxAbiHostStateOsFileDescriptors.cxAbiOsFileDescriptorMngDescriptors {
		if file.cxAbiOsFileDescriptorAccess != 0 {
			state.CxAbiHostStateFileSystem.CxAbiHostFileSystemFileCloseFon(file.cxAbiOsFileDescriptorResource)
		}
	}
	state.cxAbiHostStateStrings, state.cxAbiHostStateBuffers, state.cxAbiHostStateOsFileDescriptors = CxAbiStringMng{}, CxAbiBufferMng{}, CxAbiOsFileDescriptorMng{}
	state.CxAbiHostStateProgramRunState = nil
}
