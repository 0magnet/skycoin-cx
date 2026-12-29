package cxabi

import (
	gidtag "github.com/skycoin/skycoin-cx/t0-cx-core-gidtag"
)

// CxAbiFileCountMaximum is the most files a program may hold open at once.
const CxAbiFileCountMaximum = 256

// CxAbiFileMng names the open files of a program by gid.
type CxAbiFileMng struct {
	cxAbiFileMngFiles [CxAbiFileCountMaximum]cxAbiFile
}

// CxAbiFileMngFullCheckFof reports whether no file can be added.
func (mng *CxAbiFileMng) CxAbiFileMngFullCheckFof() bool {
	return mng.cxAbiFileMngIndexFree() < 0
}

func (mng *CxAbiFileMng) cxAbiFileMngIndexFree() int {
	for index := range mng.cxAbiFileMngFiles {
		if mng.cxAbiFileMngFiles[index].cxAbiFileAccess == 0 {
			return index
		}
	}
	return -1
}

// CxAbiFileMngFileAddFon returns the gid of the file resource, opened for access.
func (mng *CxAbiFileMng) CxAbiFileMngFileAddFon(resource int64, access CxAbiFileAccessCode) (int64, CxAbiCommandStructErrorCode) {
	index := mng.cxAbiFileMngIndexFree()
	if index < 0 {
		return 0, CxAbiCommandStructErrorCodeFileMngFull
	}
	row := &mng.cxAbiFileMngFiles[index]
	*row = cxAbiFile{resource, CxAbiGidGenerationIncrementFof(row.cxAbiFileGeneration), access}
	return CxAbiGidMakeFof(gidtag.HostAbiFile, index, row.cxAbiFileGeneration), CxAbiCommandStructErrorCodeNone
}

// CxAbiFileMngFileFindFof returns the resource and access of the file gid, false for a
// gid that names no open file.
func (mng *CxAbiFileMng) CxAbiFileMngFileFindFof(gid int64) (int64, CxAbiFileAccessCode, bool) {
	index, generation, valid := CxAbiGidIndexReadFof(gid, gidtag.HostAbiFile, CxAbiFileCountMaximum)
	if !valid || mng.cxAbiFileMngFiles[index].cxAbiFileAccess == 0 || mng.cxAbiFileMngFiles[index].cxAbiFileGeneration != generation {
		return 0, 0, false
	}
	return mng.cxAbiFileMngFiles[index].cxAbiFileResource, mng.cxAbiFileMngFiles[index].cxAbiFileAccess, true
}

// CxAbiFileMngFileRemoveFon frees the row of an open file.
func (mng *CxAbiFileMng) CxAbiFileMngFileRemoveFon(gid int64) {
	if _, _, open := mng.CxAbiFileMngFileFindFof(gid); open {
		mng.cxAbiFileMngFiles[uint32(gid)].cxAbiFileAccess = 0
	}
}
