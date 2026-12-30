package ast

import (
	"fmt"

	assert "github.com/skycoin/skycoin-cx/t0-cx-core-assert"
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

// cxIrStateGidReport ends run, because gid names none of the objects with typeTag,
// whose manager has placeCount places.
// STRHOT REPORTER: builds the assert text from the integers, #412.
//
//go:noinline
func cxIrStateGidReport(run *assert.RunInvariantState, typeTag uint8, gid int64, placeCount int) {
	objectTypeName := [...]valuetypes.CXTypeName{
		CXFunctionGidTypeNumber:            "CXFunction",
		CXLineGidTypeNumber:                "CXLine",
		CXArgumentGidTypeNumber:            "CXArgument",
		CXArgumentDebugGidTypeNumber:       "CXArgumentDebug",
		CXTypeSignatureGidTypeNumber:       "CXTypeSignature",
		CXTypeSignatureArrayGidTypeNumber:  "CXTypeSignatureArray",
		CXTypeSignatureStructGidTypeNumber: "CXTypeSignatureStruct",
		SourceFileGidTypeNumber:            "SourceFile",
	}[typeTag]
	// The bits of a gid are the same for every object, docs/GidVariants.md.
	gidTypeTag, index, generation := uint8(uint64(gid)>>56), uint32(uint64(gid)), uint32(uint64(gid)>>32)&0x00FFFFFF
	text := fmt.Sprintf("%s Gid %#x is stale, slot %d is not at generation %d", objectTypeName, gid, index, generation)
	switch {
	case gid <= 0:
		text = fmt.Sprintf("%s Gid %#x is nil or negative", objectTypeName, gid)
	case gidTypeTag != typeTag:
		text = fmt.Sprintf("%s Gid %#x has type tag %#x, want %#x", objectTypeName, gid, gidTypeTag, typeTag)
	case uint64(index) >= uint64(placeCount):
		text = fmt.Sprintf("%s Gid %#x has index %d, Cap is %d", objectTypeName, gid, index, placeCount)
	}
	assert.RunInvariantTrue(run, false, assert.ViolationText(text))
}
