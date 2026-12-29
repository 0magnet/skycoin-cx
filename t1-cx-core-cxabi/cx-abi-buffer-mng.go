package cxabi

import (
	"math"

	gidtag "github.com/skycoin/skycoin-cx/t0-cx-core-gidtag"
)

// CxAbiBufferCountMaximum is the most buffers a program may hold at once, and
// CxAbiBufferPageSizeBytes the step of their addresses.
const (
	CxAbiBufferCountMaximum  = CxAbiBufferMemorySizeBytes / CxAbiBufferPageSizeBytes
	CxAbiBufferPageSizeBytes = 4096
)

// CxAbiBufferMng places the buffers of a program in its buffer memory. Each
// starts at a multiple of CxAbiBufferPageSizeBytes and never moves.
type CxAbiBufferMng struct {
	cxAbiBufferMngBuffers   [CxAbiBufferCountMaximum]cxAbiBuffer
	cxAbiBufferMngPagesUsed [CxAbiBufferCountMaximum]bool
}

// CxAbiBufferMngBufferCreateFon takes the first free part of bufferMemory that holds
// sizeBytes, clears it and returns the gid and the address in bufferMemory.
func (mng *CxAbiBufferMng) CxAbiBufferMngBufferCreateFon(sizeBytes int64, bufferMemory []byte) (gid int64, address int64, commandError CxAbiCommandStructErrorCode) {
	if sizeBytes <= 0 {
		return 0, 0, CxAbiCommandStructErrorCodeInputOutOfRange
	}
	if sizeBytes > int64(len(bufferMemory)) {
		return 0, 0, CxAbiCommandStructErrorCodeBufferMemoryFull
	}
	index := 0
	for index < CxAbiBufferCountMaximum && mng.cxAbiBufferMngBuffers[index].cxAbiBufferReferenceCount != 0 {
		index++
	}
	if index == CxAbiBufferCountMaximum {
		return 0, 0, CxAbiCommandStructErrorCodeBufferMngFull
	}
	pagesNeeded := (int(sizeBytes) + CxAbiBufferPageSizeBytes - 1) / CxAbiBufferPageSizeBytes
	pagesFree := 0
	for page := range mng.cxAbiBufferMngPagesUsed {
		if pagesFree++; mng.cxAbiBufferMngPagesUsed[page] {
			pagesFree = 0
		}
		if pagesFree < pagesNeeded {
			continue
		}
		start := (page + 1 - pagesNeeded) * CxAbiBufferPageSizeBytes
		row := &mng.cxAbiBufferMngBuffers[index]
		*row = cxAbiBuffer{start, int(sizeBytes), CxAbiGidGenerationIncrementFof(row.cxAbiBufferGeneration), 1}
		mng.cxAbiBufferMngPagesSet(row, true)
		clear(bufferMemory[start : start+int(sizeBytes)])
		return CxAbiGidMakeFof(gidtag.HostAbiBuffer, index, row.cxAbiBufferGeneration), int64(start), CxAbiCommandStructErrorCodeNone
	}
	return 0, 0, CxAbiCommandStructErrorCodeBufferMemoryFull
}

func (mng *CxAbiBufferMng) cxAbiBufferMngPagesSet(row *cxAbiBuffer, used bool) {
	for address := row.cxAbiBufferAddress; address < row.cxAbiBufferAddress+row.cxAbiBufferSizeBytes; address += CxAbiBufferPageSizeBytes {
		mng.cxAbiBufferMngPagesUsed[address/CxAbiBufferPageSizeBytes] = used
	}
}

// cxAbiBufferMngBufferFindFof returns the row of the buffer gid, nil for a gid that names
// no buffer.
func (mng *CxAbiBufferMng) cxAbiBufferMngBufferFindFof(gid int64) *cxAbiBuffer {
	index, generation, valid := CxAbiGidIndexReadFof(gid, gidtag.HostAbiBuffer, CxAbiBufferCountMaximum)
	if !valid || mng.cxAbiBufferMngBuffers[index].cxAbiBufferReferenceCount == 0 || mng.cxAbiBufferMngBuffers[index].cxAbiBufferGeneration != generation {
		return nil
	}
	return &mng.cxAbiBufferMngBuffers[index]
}

// CxAbiBufferMngReferenceAddFon adds one use to the buffer gid.
func (mng *CxAbiBufferMng) CxAbiBufferMngReferenceAddFon(gid int64) CxAbiCommandStructErrorCode {
	row := mng.cxAbiBufferMngBufferFindFof(gid)
	switch {
	case row == nil:
		return CxAbiCommandStructErrorCodeBufferGidInvalid
	case row.cxAbiBufferReferenceCount == math.MaxUint32:
		return CxAbiCommandStructErrorCodeReferenceCountFull
	}
	row.cxAbiBufferReferenceCount++
	return CxAbiCommandStructErrorCodeNone
}

// CxAbiBufferMngReferenceRemoveFon takes one use from the buffer gid and frees it at 0.
func (mng *CxAbiBufferMng) CxAbiBufferMngReferenceRemoveFon(gid int64) CxAbiCommandStructErrorCode {
	row := mng.cxAbiBufferMngBufferFindFof(gid)
	if row == nil {
		return CxAbiCommandStructErrorCodeBufferGidInvalid
	}
	row.cxAbiBufferReferenceCount--
	if row.cxAbiBufferReferenceCount == 0 {
		mng.cxAbiBufferMngPagesSet(row, false)
	}
	return CxAbiCommandStructErrorCodeNone
}

// CxAbiBufferMngBufferBytesFindFof returns count bytes of the buffer gid from start on, in
// place in bufferMemory.
func (mng *CxAbiBufferMng) CxAbiBufferMngBufferBytesFindFof(gid int64, start int64, count int64, bufferMemory []byte) ([]byte, CxAbiCommandStructErrorCode) {
	row := mng.cxAbiBufferMngBufferFindFof(gid)
	if row == nil {
		return nil, CxAbiCommandStructErrorCodeBufferGidInvalid
	}
	sizeBytes := int64(row.cxAbiBufferSizeBytes)
	if start < 0 || count < 0 || start > sizeBytes || count > sizeBytes-start {
		return nil, CxAbiCommandStructErrorCodeInputOutOfRange
	}
	first := int64(row.cxAbiBufferAddress) + start
	return bufferMemory[first : first+count : first+count], CxAbiCommandStructErrorCodeNone
}
