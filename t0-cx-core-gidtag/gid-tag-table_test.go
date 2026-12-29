package gidtag

import "testing"

// TestFunctionalTableTags checks every tag of GidTagTable: no two share a value or a name,
// each lies in its range, no range is reserved, and GidTagNameTable agrees.
func TestFunctionalTableTags(t *testing.T) {
	values := map[uint8]GidTagConstantName{}
	names := map[GidTagConstantName]bool{}
	for _, tag := range GidTagTable {
		if other, taken := values[tag.GidTagDefinitionValue]; taken {
			t.Errorf("tag %#x of %s is taken by %s", tag.GidTagDefinitionValue, tag.GidTagDefinitionName, other)
		}
		values[tag.GidTagDefinitionValue] = tag.GidTagDefinitionName
		if names[tag.GidTagDefinitionName] {
			t.Errorf("tag name %s is used twice", tag.GidTagDefinitionName)
		}
		names[tag.GidTagDefinitionName] = true
		if tag.GidTagDefinitionValue < tag.GidTagDefinitionRange.GidTagRangeFirst || tag.GidTagDefinitionValue > tag.GidTagDefinitionRange.GidTagRangeLast {
			t.Errorf("tag %#x of %s is outside its range %s, %#x to %#x",
				tag.GidTagDefinitionValue, tag.GidTagDefinitionName, tag.GidTagDefinitionRange.GidTagRangeName, tag.GidTagDefinitionRange.GidTagRangeFirst, tag.GidTagDefinitionRange.GidTagRangeLast)
		}
		if tag.GidTagDefinitionRange == GidTagRangeReserved {
			t.Errorf("tag %#x of %s is in the reserved range", tag.GidTagDefinitionValue, tag.GidTagDefinitionName)
		}
		if tag.GidTagDefinitionVariant < GidVariantObject || tag.GidTagDefinitionVariant > GidVariantLibraryResource || tag.GidTagDefinitionOwner == "" {
			t.Errorf("tag %#x of %s has variant %d and owner %q", tag.GidTagDefinitionValue, tag.GidTagDefinitionName, tag.GidTagDefinitionVariant, tag.GidTagDefinitionOwner)
		}
		if GidTagNameTable[tag.GidTagDefinitionValue] != tag.GidTagDefinitionName {
			t.Errorf("GidTagNameTable names tag %#x %q, want %s, run make generate-gidtags", tag.GidTagDefinitionValue, GidTagNameTable[tag.GidTagDefinitionValue], tag.GidTagDefinitionName)
		}
	}
	for value, name := range GidTagNameTable {
		if name != "" && values[uint8(value)] != name {
			t.Errorf("GidTagNameTable names tag %#x %s, which is not in GidTagTable", value, name)
		}
	}
}

// TestFunctionalRangeTable checks that the ranges run from 0x01 to 0x7F in order
// without a gap or an overlap.
func TestFunctionalRangeTable(t *testing.T) {
	next := 0x01
	for _, tagRange := range GidTagRangeTable {
		if int(tagRange.GidTagRangeFirst) != next || tagRange.GidTagRangeLast < tagRange.GidTagRangeFirst {
			t.Errorf("range %s is %#x to %#x, want it to start at %#x", tagRange.GidTagRangeName, tagRange.GidTagRangeFirst, tagRange.GidTagRangeLast, next)
		}
		next = int(tagRange.GidTagRangeLast) + 1
	}
	if next != 0x80 {
		t.Errorf("the ranges end at %#x, want 0x7F", next-1)
	}
}
