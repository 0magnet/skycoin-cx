package cxabi

// CxAbiOsFileDescriptorCountMaximum is the most files a program may hold open at once.
const CxAbiOsFileDescriptorCountMaximum = 256

// CxAbiOsFileDescriptorMng holds the open files of a program by descriptor.
type CxAbiOsFileDescriptorMng struct {
	cxAbiOsFileDescriptorMngDescriptors [CxAbiOsFileDescriptorCountMaximum]cxAbiOsFileDescriptor
}

// CxAbiOsFileDescriptorMngFullCheckFof reports whether no file can be added.
func (mng *CxAbiOsFileDescriptorMng) CxAbiOsFileDescriptorMngFullCheckFof() bool {
	return mng.cxAbiOsFileDescriptorMngIndexFree() < 0
}

func (mng *CxAbiOsFileDescriptorMng) cxAbiOsFileDescriptorMngIndexFree() int {
	for index := range mng.cxAbiOsFileDescriptorMngDescriptors {
		if mng.cxAbiOsFileDescriptorMngDescriptors[index].cxAbiOsFileDescriptorAccess == 0 {
			return index
		}
	}
	return -1
}

// CxAbiOsFileDescriptorMngDescriptorAddFon returns the descriptor of a file opened for access.
func (mng *CxAbiOsFileDescriptorMng) CxAbiOsFileDescriptorMngDescriptorAddFon(resource int64, access CxAbiOsFileDescriptorAccessCode) (int64, CxAbiCommandStructErrorCode) {
	index := mng.cxAbiOsFileDescriptorMngIndexFree()
	if index < 0 {
		return 0, CxAbiCommandStructErrorCodeOsFileDescriptorMngFull
	}
	row := &mng.cxAbiOsFileDescriptorMngDescriptors[index]
	*row = cxAbiOsFileDescriptor{resource, row.cxAbiOsFileDescriptorGeneration%CxAbiOsFileDescriptorGidGenerationLast + CxAbiOsFileDescriptorGidGenerationFirst, access}
	return int64(CxAbiOsFileDescriptorGidMake(row.cxAbiOsFileDescriptorGeneration, uint32(index))), CxAbiCommandStructErrorCodeNone
}

// CxAbiOsFileDescriptorMngDescriptorFindFof returns the resource and access of the open file
// of descriptor, false when it names none, as after a close.
func (mng *CxAbiOsFileDescriptorMng) CxAbiOsFileDescriptorMngDescriptorFindFof(descriptor int64) (int64, CxAbiOsFileDescriptorAccessCode, bool) {
	index := CxAbiOsFileDescriptorGidReadIndex(CxAbiOsFileDescriptorGid(descriptor))
	if index >= CxAbiOsFileDescriptorCountMaximum {
		return 0, 0, false
	}
	row := &mng.cxAbiOsFileDescriptorMngDescriptors[index]
	if row.cxAbiOsFileDescriptorAccess == 0 || CxAbiOsFileDescriptorGid(descriptor) != CxAbiOsFileDescriptorGidMake(row.cxAbiOsFileDescriptorGeneration, index) {
		return 0, 0, false
	}
	return row.cxAbiOsFileDescriptorResource, row.cxAbiOsFileDescriptorAccess, true
}

// CxAbiOsFileDescriptorMngDescriptorRemoveFon frees the row of an open file.
func (mng *CxAbiOsFileDescriptorMng) CxAbiOsFileDescriptorMngDescriptorRemoveFon(descriptor int64) {
	if _, _, open := mng.CxAbiOsFileDescriptorMngDescriptorFindFof(descriptor); open {
		mng.cxAbiOsFileDescriptorMngDescriptors[CxAbiOsFileDescriptorGidReadIndex(CxAbiOsFileDescriptorGid(descriptor))].cxAbiOsFileDescriptorAccess = 0
	}
}
