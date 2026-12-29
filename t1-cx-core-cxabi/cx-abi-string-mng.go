package cxabi

import (
	"bytes"
	"math"

	gidtag "github.com/skycoin/skycoin-cx/t0-cx-core-gidtag"
)

// CxAbiStringCountMaximum is the most strings a program may hold at once.
const CxAbiStringCountMaximum = 1024

// CxAbiStringMng stores the strings of a program by gid. Equal bytes have one gid
// and a reference count.
type CxAbiStringMng struct {
	cxAbiStringMngStrings []cxAbiString
	// cxAbiStringMngBuckets and cxAbiStringMngFree hold a row plus 1, 0 for none.
	cxAbiStringMngBuckets [CxAbiStringCountMaximum]int32
	cxAbiStringMngFree    int32
}

// CxAbiStringMngStringCreateFon keeps a copy of text and returns its gid. Text that is stored
// already gets the same gid and one more use.
func (mng *CxAbiStringMng) CxAbiStringMngStringCreateFon(text []byte) (int64, CxAbiCommandStructErrorCode) {
	hash := uint32(2166136261)
	for _, character := range text {
		hash = (hash ^ uint32(character)) * 16777619
	}
	bucket := &mng.cxAbiStringMngBuckets[hash%CxAbiStringCountMaximum]
	for next := *bucket; next != 0; next = mng.cxAbiStringMngStrings[next-1].cxAbiStringNext {
		row := &mng.cxAbiStringMngStrings[next-1]
		if row.cxAbiStringHash == hash && bytes.Equal(row.cxAbiStringText, text) {
			if row.cxAbiStringReferenceCount == math.MaxUint32 {
				return 0, CxAbiCommandStructErrorCodeReferenceCountFull
			}
			row.cxAbiStringReferenceCount++
			return CxAbiGidMakeFof(gidtag.HostAbiString, int(next-1), row.cxAbiStringGeneration), CxAbiCommandStructErrorCodeNone
		}
	}
	index := int(mng.cxAbiStringMngFree) - 1
	switch {
	case index >= 0:
		mng.cxAbiStringMngFree = mng.cxAbiStringMngStrings[index].cxAbiStringNext
	case len(mng.cxAbiStringMngStrings) == CxAbiStringCountMaximum:
		return 0, CxAbiCommandStructErrorCodeStringMngFull
	default:
		index = len(mng.cxAbiStringMngStrings)
		mng.cxAbiStringMngStrings = append(mng.cxAbiStringMngStrings, cxAbiString{})
	}
	row := &mng.cxAbiStringMngStrings[index]
	row.cxAbiStringText = append(row.cxAbiStringText[:0], text...)
	row.cxAbiStringHash = hash
	row.cxAbiStringGeneration = CxAbiGidGenerationIncrementFof(row.cxAbiStringGeneration)
	row.cxAbiStringReferenceCount = 1
	row.cxAbiStringNext = *bucket
	*bucket = int32(index) + 1
	return CxAbiGidMakeFof(gidtag.HostAbiString, index, row.cxAbiStringGeneration), CxAbiCommandStructErrorCodeNone
}

// CxAbiStringMngStringBytesFindFof returns the bytes of the string gid, false for a gid that is
// not stored. The caller must not change them.
func (mng *CxAbiStringMng) CxAbiStringMngStringBytesFindFof(gid int64) ([]byte, bool) {
	index, generation, valid := CxAbiGidIndexReadFof(gid, gidtag.HostAbiString, len(mng.cxAbiStringMngStrings))
	if !valid || mng.cxAbiStringMngStrings[index].cxAbiStringReferenceCount == 0 || mng.cxAbiStringMngStrings[index].cxAbiStringGeneration != generation {
		return nil, false
	}
	return mng.cxAbiStringMngStrings[index].cxAbiStringText, true
}

// CxAbiStringMngReferenceRemoveFon takes one use from the string gid and frees it at 0.
func (mng *CxAbiStringMng) CxAbiStringMngReferenceRemoveFon(gid int64) CxAbiCommandStructErrorCode {
	if _, stored := mng.CxAbiStringMngStringBytesFindFof(gid); !stored {
		return CxAbiCommandStructErrorCodeStringGidInvalid
	}
	index := int32(uint32(gid))
	row := &mng.cxAbiStringMngStrings[index]
	row.cxAbiStringReferenceCount--
	if row.cxAbiStringReferenceCount > 0 {
		return CxAbiCommandStructErrorCodeNone
	}
	link := &mng.cxAbiStringMngBuckets[row.cxAbiStringHash%CxAbiStringCountMaximum]
	for *link != index+1 {
		link = &mng.cxAbiStringMngStrings[*link-1].cxAbiStringNext
	}
	*link = row.cxAbiStringNext
	row.cxAbiStringNext = mng.cxAbiStringMngFree
	mng.cxAbiStringMngFree = index + 1
	return CxAbiCommandStructErrorCodeNone
}
