package cxabi

import (
	"strconv"
	"testing"
)

func TestFunctionalStringTableFull(t *testing.T) {
	table := &CxAbiStringMng{}
	ids := make([]int64, CxAbiStringCountMaximum)
	for index := range ids {
		gid, commandError := table.CxAbiStringMngStringCreateFon([]byte(strconv.Itoa(index)))
		if commandError != CxAbiCommandStructErrorCodeNone {
			t.Fatalf("string %d: error %d", index, commandError)
		}
		ids[index] = gid
	}
	if _, commandError := table.CxAbiStringMngStringCreateFon([]byte("more")); commandError != CxAbiCommandStructErrorCodeStringMngFull {
		t.Errorf("a full table gives error %d", commandError)
	}
	for index, gid := range ids {
		if text, stored := table.CxAbiStringMngStringBytesFindFof(gid); !stored || string(text) != strconv.Itoa(index) {
			t.Fatalf("string %d is %q, %v", index, text, stored)
		}
	}
	if commandError := table.CxAbiStringMngReferenceRemoveFon(ids[7]); commandError != CxAbiCommandStructErrorCodeNone {
		t.Fatal(commandError)
	}
	gid, commandError := table.CxAbiStringMngStringCreateFon([]byte("more"))
	if commandError != CxAbiCommandStructErrorCodeNone || gid == ids[7] {
		t.Errorf("after a release: gid %#x, old gid %#x, error %d", gid, ids[7], commandError)
	}
}

func TestFunctionalBufferTableFull(t *testing.T) {
	table, memory := &CxAbiBufferMng{}, make([]byte, CxAbiBufferMemorySizeBytes)
	ids := make([]int64, CxAbiBufferCountMaximum)
	for index := range ids {
		gid, address, commandError := table.CxAbiBufferMngBufferCreateFon(1, memory)
		if commandError != CxAbiCommandStructErrorCodeNone || address != int64(index*CxAbiBufferPageSizeBytes) {
			t.Fatalf("buffer %d: address %d, error %d", index, address, commandError)
		}
		ids[index] = gid
	}
	if _, _, commandError := table.CxAbiBufferMngBufferCreateFon(1, memory); commandError != CxAbiCommandStructErrorCodeBufferMngFull {
		t.Errorf("a full table gives error %d", commandError)
	}
	for _, index := range []int{4, 6} {
		if commandError := table.CxAbiBufferMngReferenceRemoveFon(ids[index]); commandError != CxAbiCommandStructErrorCodeNone {
			t.Fatal(commandError)
		}
	}
	if _, _, commandError := table.CxAbiBufferMngBufferCreateFon(2*CxAbiBufferPageSizeBytes, memory); commandError != CxAbiCommandStructErrorCodeBufferMemoryFull {
		t.Errorf("two free pages apart give error %d", commandError)
	}
	if commandError := table.CxAbiBufferMngReferenceRemoveFon(ids[5]); commandError != CxAbiCommandStructErrorCodeNone {
		t.Fatal(commandError)
	}
	if _, address, commandError := table.CxAbiBufferMngBufferCreateFon(3*CxAbiBufferPageSizeBytes, memory); commandError != CxAbiCommandStructErrorCodeNone || address != 4*CxAbiBufferPageSizeBytes {
		t.Errorf("three free pages give address %d, error %d", address, commandError)
	}
}

// A gid of another tag, of a row outside the table or of generation 0 names
// nothing.
func TestFunctionalResourceGidForeign(t *testing.T) {
	strings, buffers, memory := &CxAbiStringMng{}, &CxAbiBufferMng{}, make([]byte, CxAbiBufferMemorySizeBytes)
	stringID, _ := strings.CxAbiStringMngStringCreateFon([]byte("a"))
	bufferID, _, _ := buffers.CxAbiBufferMngBufferCreateFon(8, memory)
	for _, gid := range []int64{0, -1, stringID, bufferID + 1, bufferID + CxAbiBufferCountMaximum, int64(CxAbiBufferGidMake(0, CxAbiBufferGidReadIndex(CxAbiBufferGid(bufferID))))} {
		if commandError := buffers.CxAbiBufferMngReferenceAddFon(gid); commandError != CxAbiCommandStructErrorCodeBufferGidInvalid {
			t.Errorf("buffer gid %#x gives error %d", gid, commandError)
		}
	}
	for _, gid := range []int64{0, -1, bufferID, stringID + 1} {
		if commandError := strings.CxAbiStringMngReferenceRemoveFon(gid); commandError != CxAbiCommandStructErrorCodeStringGidInvalid {
			t.Errorf("string gid %#x gives error %d", gid, commandError)
		}
	}
}
