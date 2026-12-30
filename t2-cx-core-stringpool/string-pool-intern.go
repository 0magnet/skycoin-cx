// Package stringpool interns the names of the compiler IR, see #413 and
// docs/ObjectModel.md. A StringGid names one interned byte string, and equal
// strings have equal Gids, so comparing two names is comparing two integers.
package stringpool

import (
	"fmt"

	assert "github.com/skycoin/skycoin-cx/t0-cx-core-assert"
)

// stringPoolBucketsMinimum is the smallest hash table, in buckets.
const stringPoolBucketsMinimum = 16

// stringPoolSlotCountLast is the most strings a pool can hold, so a slot count fits in
// uint32.
const stringPoolSlotCountLast uint64 = 1<<32 - 1

// stringPoolHash is the 32 bit FNV-1a hash of text,
// see https://datatracker.ietf.org/doc/html/draft-eastlake-fnv section 2.
func stringPoolHash(text []byte) uint32 {
	hash := uint32(2166136261)
	for _, b := range text {
		hash ^= uint32(b)
		hash *= 16777619
	}
	return hash
}

// stringPoolGidOf returns the gid of slot. A string is never removed, so every gid
// keeps the first generation. StringGidNil is the empty string.
func stringPoolGidOf(slot uint32) StringGid {
	return StringGidMake(StringGidGenerationFirst, slot)
}

// stringPoolGidReport ends run, because gid names none of the slots strings.
// STRHOT REPORTER: builds the assert text from the integers, #412.
//
//go:noinline
func stringPoolGidReport(run *assert.RunInvariantState, gid StringGid, slots int) {
	text := fmt.Sprintf("String Gid %#x has generation %#x, want %#x", int64(gid), StringGidReadGeneration(gid), StringGidGenerationFirst)
	switch typeTag, slot := StringGidReadTypeNumber(gid), StringGidReadIndex(gid); {
	case gid <= StringGidNil:
		text = fmt.Sprintf("String Gid %#x is nil or negative", int64(gid))
	case typeTag != StringGidTypeNumber:
		text = fmt.Sprintf("String Gid %#x has type tag %#x, want %#x", int64(gid), typeTag, StringGidTypeNumber)
	case uint64(slot) >= uint64(slots):
		text = fmt.Sprintf("String Gid %#x has index %d, Cap is %d", int64(gid), slot, slots)
	}
	assert.RunInvariantTrue(run, false, assert.ViolationText(text))
}

// stringPoolInternFrozenReport asserts the StringPoolIntern of text on a
// frozen pool.
// STRHOT REPORTER: builds the assert text from the bytes, #412.
//
//go:noinline
func stringPoolInternFrozenReport(run *assert.RunInvariantState, text []byte) {
	assert.RunInvariantTrue(run, false, assert.ViolationText(fmt.Sprintf("StringPoolIntern of %q on a frozen pool", string(text))))
}

// stringPoolFullReport asserts a pool that holds slots strings in an arena
// of arenaSizeBytes bytes and has no room for one more.
// STRHOT REPORTER: builds the assert text from the integers, #412.
//
//go:noinline
func stringPoolFullReport(run *assert.RunInvariantState, slots int, arenaSizeBytes int) {
	assert.RunInvariantTrue(run, false, assert.ViolationText(fmt.Sprintf("StringPool full at %d strings and %d bytes", slots, arenaSizeBytes)))
}
