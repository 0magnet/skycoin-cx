package main

// objmodelgenTemplates holds the gid, mng and test templates. Messages are
// built only on failure, so a check costs a compare on the hot path.
const objmodelgenTemplates = `
{{- define "gid" -}}
package ast

import (
	gidtag "github.com/skycoin/skycoin-cx/t0-cx-core-gidtag"
	objmodel "github.com/skycoin/skycoin-cx/t1-cx-core-objmodel"
)

// {{.Object}}Gid names one {{.Object}} in its manager, see docs/ObjectModel.md.
type {{.Object}}Gid int64

const (
	{{.Object}}GidTypeTag objmodel.TypeTag = gidtag.{{.Object}}
	{{.Object}}GidNil     {{.Object}}Gid      = 0
)
{{end}}

{{- define "mng" -}}
package ast

import (
	"fmt"

	assert "github.com/skycoin/skycoin-cx/t0-cx-core-assert"
	objmodel "github.com/skycoin/skycoin-cx/t1-cx-core-objmodel"
)

// {{.Object}}Mng is the only place a {{.Object}} is allocated and released, a
// linear array of slots and, between two grow boundaries, overflow pages,
// see docs/ObjectModel.md.
type {{.Object}}Mng struct {
	{{.Object}}MngObjects     []{{.Object}} // the slots below its len, merged with the overflow pages at a grow boundary
	{{.Object}}MngOverflow    [][]{{.Object}} // pages Alloc adds when every slot is used, the slots from len of Objects on
	{{.Object}}MngOverflowPageSize int // slots in each overflow page
	{{.Object}}MngGenerations []uint32 // generation of each slot, 0 while never used, len is the Cap
	{{.Object}}MngLive        []bool // slot holds a live object
	{{.Object}}MngFree        []uint32 // released slots that can be reused
	{{.Object}}MngNext        uint32 // first slot never used
	{{.Object}}MngRetired     uint32 // slots retired at objmodel.GidGenerationLast
	{{.Object}}MngLen         int // live objects
	{{.Object}}MngGrowable    bool // Alloc may add overflow pages and the grow boundary may grow it
	{{.Object}}MngRunInvariant *assert.RunInvariantState // the run a failed check ends
}

// {{.Object}}MngInitializeFon sets the Cap and whether the manager may grow.
func (manager *{{.Object}}Mng) {{.Object}}MngInitializeFon(run *assert.RunInvariantState, capacity int, growable bool) {
	if manager.{{.Object}}MngLen != 0 || capacity < 0 || uint64(capacity) > objmodel.GidCapMax {
		objmodel.GidMngInitFailureReport(run, {{.Object}}GidTypeTag, manager.{{.Object}}MngLen, capacity)
	}
	*manager = {{.Object}}Mng{
		{{.Object}}MngObjects:     make([]{{.Object}}, capacity),
		{{.Object}}MngGenerations: make([]uint32, capacity),
		{{.Object}}MngLive:        make([]bool, capacity),
		{{.Object}}MngGrowable:    growable,
		{{.Object}}MngRunInvariant: run,
	}
}

// {{.Object}}AllocateFon returns the Gid of a new zero {{.Object}}. It never moves an
// object, so a Get pointer stays valid until the next grow boundary. A full
// growable manager adds an overflow page, a full fixed one asserts.
func (manager *{{.Object}}Mng) {{.Object}}AllocateFon() {{.Object}}Gid {
	var index uint32
	if free := len(manager.{{.Object}}MngFree); free > 0 {
		index = manager.{{.Object}}MngFree[free-1]
		manager.{{.Object}}MngFree = manager.{{.Object}}MngFree[:free-1]
	} else {
		if int(manager.{{.Object}}MngNext) == len(manager.{{.Object}}MngGenerations) {
			manager.{{.Object}}MngOverflowPageAddFon()
		}
		index = manager.{{.Object}}MngNext
		manager.{{.Object}}MngNext++
		manager.{{.Object}}MngGenerations[index] = objmodel.GidGenerationFirst
	}
	*manager.{{.Object}}MngSlotReadFof(index) = {{.Object}}{}
	manager.{{.Object}}MngLive[index] = true
	manager.{{.Object}}MngLen++
	if manager.{{.Object}}MngLen != int(manager.{{.Object}}MngNext)-len(manager.{{.Object}}MngFree)-int(manager.{{.Object}}MngRetired) {
		assert.RunInvariantTrue(manager.{{.Object}}MngRunInvariant, false, assert.ViolationText(fmt.Sprintf("{{.Object}}AllocateFon: Len %d is not the live slot count", manager.{{.Object}}MngLen)))
	}
	return {{.Object}}Gid(objmodel.GidCompose(manager.{{.Object}}MngRunInvariant, {{.Object}}GidTypeTag, manager.{{.Object}}MngGenerations[index], index))
}

// {{.Object}}MngOverflowPageAddFon adds an overflow page to a full manager. A fixed
// manager or one at objmodel.GidCapMax asserts.
func (manager *{{.Object}}Mng) {{.Object}}MngOverflowPageAddFon() {
	capacity := len(manager.{{.Object}}MngGenerations)
	if !manager.{{.Object}}MngGrowable || uint64(capacity) >= objmodel.GidCapMax {
		assert.RunInvariantTrue(manager.{{.Object}}MngRunInvariant, false, assert.ViolationText(fmt.Sprintf("{{.Object}}AllocateFon on a full manager, Cap %d", capacity)))
	}
	if len(manager.{{.Object}}MngOverflow) == 0 {
		manager.{{.Object}}MngOverflowPageSize = max(len(manager.{{.Object}}MngObjects)/4, 16)
	}
	pageSize := manager.{{.Object}}MngOverflowPageSize
	manager.{{.Object}}MngOverflow = append(manager.{{.Object}}MngOverflow, make([]{{.Object}}, pageSize))
	slots := int(min(uint64(pageSize), objmodel.GidCapMax-uint64(capacity)))
	manager.{{.Object}}MngGenerations = append(manager.{{.Object}}MngGenerations, make([]uint32, slots)...)
	manager.{{.Object}}MngLive = append(manager.{{.Object}}MngLive, make([]bool, slots)...)
}

// {{.Object}}MngSlotReadFof returns the object in slot index, below the Cap, without
// checking that it is live.
func (manager *{{.Object}}Mng) {{.Object}}MngSlotReadFof(index uint32) *{{.Object}} {
	if objects := manager.{{.Object}}MngObjects; uint64(index) < uint64(len(objects)) {
		return &objects[index]
	}
	return manager.{{.Object}}MngOverflowPageSlotReadFof(index)
}

// {{.Object}}MngOverflowPageSlotReadFof returns the object in slot index of an overflow page.
func (manager *{{.Object}}Mng) {{.Object}}MngOverflowPageSlotReadFof(index uint32) *{{.Object}} {
	offset := int(index) - len(manager.{{.Object}}MngObjects)
	pageSize := manager.{{.Object}}MngOverflowPageSize
	return &manager.{{.Object}}MngOverflow[offset/pageSize][offset%pageSize]
}

// {{.Object}}ReleaseFon zeroes the object and frees its slot. The slot's
// generation goes up by one, and a slot reaching objmodel.GidGenerationLast
// is retired instead of reused.
func (manager *{{.Object}}Mng) {{.Object}}ReleaseFon(gid {{.Object}}Gid) {
	index := objmodel.GidIndex(int64(gid))
	if objmodel.GidTypeTag(int64(gid)) != {{.Object}}GidTypeTag || uint64(index) >= uint64(len(manager.{{.Object}}MngLive)) ||
		!manager.{{.Object}}MngLive[index] || manager.{{.Object}}MngGenerations[index] != objmodel.GidGeneration(int64(gid)) {
		objmodel.GidAssertFailure(manager.{{.Object}}MngRunInvariant, int64(gid), {{.Object}}GidTypeTag, len(manager.{{.Object}}MngLive))
		if !manager.{{.Object}}MngLive[index] {
			assert.RunInvariantTrue(manager.{{.Object}}MngRunInvariant, false, assert.ViolationText(fmt.Sprintf("{{.Object}}ReleaseFon of slot %d, which is not live, a double release", index)))
		}
		assert.RunInvariantTrue(manager.{{.Object}}MngRunInvariant, false, assert.ViolationText(fmt.Sprintf("{{.Object}}ReleaseFon of a stale Gid %#x, slot %d is at generation %d", int64(gid), index, manager.{{.Object}}MngGenerations[index])))
	}
	*manager.{{.Object}}MngSlotReadFof(index) = {{.Object}}{}
	manager.{{.Object}}MngLive[index] = false
	manager.{{.Object}}MngGenerations[index]++
	if manager.{{.Object}}MngGenerations[index] == objmodel.GidGenerationLast {
		manager.{{.Object}}MngRetired++
	} else {
		manager.{{.Object}}MngFree = append(manager.{{.Object}}MngFree, index)
	}
	manager.{{.Object}}MngLen--
	if manager.{{.Object}}MngLen < 0 || manager.{{.Object}}MngLen != int(manager.{{.Object}}MngNext)-len(manager.{{.Object}}MngFree)-int(manager.{{.Object}}MngRetired) {
		assert.RunInvariantTrue(manager.{{.Object}}MngRunInvariant, false, assert.ViolationText(fmt.Sprintf("{{.Object}}ReleaseFon: Len %d is not the live slot count", manager.{{.Object}}MngLen)))
	}
}

// {{.Object}}ReadFof returns a borrowed pointer to the object. It is stale after the
// next grow boundary or a Release of gid.
func (manager *{{.Object}}Mng) {{.Object}}ReadFof(gid {{.Object}}Gid) *{{.Object}} {
	index := objmodel.GidIndex(int64(gid))
	if objmodel.GidTypeTag(int64(gid)) != {{.Object}}GidTypeTag || uint64(index) >= uint64(len(manager.{{.Object}}MngLive)) ||
		!manager.{{.Object}}MngLive[index] || manager.{{.Object}}MngGenerations[index] != objmodel.GidGeneration(int64(gid)) {
		objmodel.GidGetFailureReport(manager.{{.Object}}MngRunInvariant, int64(gid), {{.Object}}GidTypeTag, len(manager.{{.Object}}MngLive), manager.{{.Object}}MngLive, manager.{{.Object}}MngGenerations)
	}
	return manager.{{.Object}}MngSlotReadFof(index)
}

// {{.Object}}CountReadFof is the number of live objects.
func (manager *{{.Object}}Mng) {{.Object}}CountReadFof() int {
	return manager.{{.Object}}MngLen
}

// {{.Object}}SlotCountReadFof is the number of slots, retired ones and overflow pages
// included.
func (manager *{{.Object}}Mng) {{.Object}}SlotCountReadFof() int {
	return len(manager.{{.Object}}MngGenerations)
}

// {{.Object}}MngOverflowPagesMergeFon merges the overflow pages into one array that
// holds every slot used so far plus a quarter more, and returns the old and
// new len of the array. It moves the array, so it runs only where no Get
// pointer is held.
func (manager *{{.Object}}Mng) {{.Object}}MngOverflowPagesMergeFon() (int, int) {
	stored := len(manager.{{.Object}}MngObjects)
	if len(manager.{{.Object}}MngOverflow) == 0 {
		return stored, stored
	}
	used := uint64(manager.{{.Object}}MngNext)
	grown := min(used+used/4, objmodel.GidCapMax)
	objects := make([]{{.Object}}, grown)
	copied := copy(objects, manager.{{.Object}}MngObjects)
	for _, page := range manager.{{.Object}}MngOverflow {
		copied += copy(objects[copied:], page)
	}
	manager.{{.Object}}MngObjects = objects
	manager.{{.Object}}MngOverflow = nil
	manager.{{.Object}}MngOverflowPageSize = 0
	generations := make([]uint32, grown)
	copy(generations, manager.{{.Object}}MngGenerations)
	manager.{{.Object}}MngGenerations = generations
	live := make([]bool, grown)
	copy(live, manager.{{.Object}}MngLive)
	manager.{{.Object}}MngLive = live
	return stored, int(grown)
}

// {{.Object}}MngArraysReleaseFon asserts that Len is 0 and drops the arrays, which leaves
// Cap at 0.
func (manager *{{.Object}}Mng) {{.Object}}MngArraysReleaseFon() {
	if manager.{{.Object}}MngLen != 0 {
		assert.RunInvariantTrue(manager.{{.Object}}MngRunInvariant, false, assert.ViolationText(fmt.Sprintf("{{.Object}}MngArraysReleaseFon with %d live objects, a leak", manager.{{.Object}}MngLen)))
	}
	*manager = {{.Object}}Mng{}
}
{{end}}

{{- define "test" -}}
package ast

import (
	"testing"

	gidtag "github.com/skycoin/skycoin-cx/t0-cx-core-gidtag"
	assert "github.com/skycoin/skycoin-cx/t0-cx-core-assert"
	objmodel "github.com/skycoin/skycoin-cx/t1-cx-core-objmodel"
)

func {{.Object}}MngTestCheck(t *testing.T, manager *{{.Object}}Mng, step string, wantLen int, wantCap int) {
	t.Helper()
	if manager.{{.Object}}CountReadFof() != wantLen || manager.{{.Object}}SlotCountReadFof() != wantCap {
		t.Fatalf("%s: Len %d Cap %d, want %d and %d", step, manager.{{.Object}}CountReadFof(), manager.{{.Object}}SlotCountReadFof(), wantLen, wantCap)
	}
}

func TestUnreachableAssert{{.Object}}MngRetirement(t *testing.T) {
	var manager {{.Object}}Mng
	manager.{{.Object}}MngInitializeFon(&assert.RunInvariantState{}, 2, false)
	manager.{{.Object}}AllocateFon()
	manager.{{.Object}}MngGenerations[0] = objmodel.GidGenerationLast - 1
	manager.{{.Object}}ReleaseFon({{.Object}}Gid(objmodel.GidCompose(nil, {{.Object}}GidTypeTag, objmodel.GidGenerationLast-1, 0)))
	{{.Object}}MngTestCheck(t, &manager, "retire", 0, 2)
	if manager.{{.Object}}MngRetired != 1 || len(manager.{{.Object}}MngFree) != 0 {
		t.Fatalf("retired %d free %d, want 1 and 0", manager.{{.Object}}MngRetired, len(manager.{{.Object}}MngFree))
	}
	next := manager.{{.Object}}AllocateFon()
	if objmodel.GidIndex(int64(next)) != 1 {
		t.Fatalf("Alloc after retirement took slot %d, want 1", objmodel.GidIndex(int64(next)))
	}
	manager.{{.Object}}ReleaseFon(next)
	manager.{{.Object}}MngArraysReleaseFon()
	{{.Object}}MngTestCheck(t, &manager, "teardown", 0, 0)
}

// {{.Object}}MngTestAsserts are the cases that must end the run, with
// a part of the message.
var {{.Object}}MngTestAsserts = map[string]struct {
	run  func(manager *{{.Object}}Mng)
	want string
}{
	"get nil": {func(manager *{{.Object}}Mng) { manager.{{.Object}}ReadFof({{.Object}}GidNil) }, "is nil or negative"},
	"get negative": {func(manager *{{.Object}}Mng) { manager.{{.Object}}ReadFof(-1) }, "is nil or negative"},
	"get other type": {func(manager *{{.Object}}Mng) {
		manager.{{.Object}}AllocateFon()
		manager.{{.Object}}ReadFof({{.Object}}Gid(objmodel.GidCompose(nil, {{.OtherTag}}, 1, 0)))
	}, "has type tag"},
	"get index at cap": {func(manager *{{.Object}}Mng) {
		manager.{{.Object}}AllocateFon()
		manager.{{.Object}}ReadFof({{.Object}}Gid(objmodel.GidCompose(nil, {{.Object}}GidTypeTag, 1, 1)))
	}, "Cap is 1"},
	"get released": {func(manager *{{.Object}}Mng) {
		gid := manager.{{.Object}}AllocateFon()
		manager.{{.Object}}ReleaseFon(gid)
		manager.{{.Object}}ReadFof(gid)
	}, "which is not live"},
	"get stale": {func(manager *{{.Object}}Mng) {
		gid := manager.{{.Object}}AllocateFon()
		manager.{{.Object}}ReleaseFon(gid)
		manager.{{.Object}}AllocateFon()
		manager.{{.Object}}ReadFof(gid)
	}, "stale Gid"},
	"release double": {func(manager *{{.Object}}Mng) {
		gid := manager.{{.Object}}AllocateFon()
		manager.{{.Object}}ReleaseFon(gid)
		manager.{{.Object}}ReleaseFon(gid)
	}, "a double release"},
	"release stale": {func(manager *{{.Object}}Mng) {
		gid := manager.{{.Object}}AllocateFon()
		manager.{{.Object}}ReleaseFon(gid)
		manager.{{.Object}}AllocateFon()
		manager.{{.Object}}ReleaseFon(gid)
	}, "stale Gid"},
	"alloc full": {func(manager *{{.Object}}Mng) {
		manager.{{.Object}}AllocateFon()
		manager.{{.Object}}AllocateFon()
	}, "on a full manager"},
	"alloc retired full": {func(manager *{{.Object}}Mng) {
		manager.{{.Object}}AllocateFon()
		manager.{{.Object}}MngGenerations[0] = objmodel.GidGenerationLast - 1
		manager.{{.Object}}ReleaseFon({{.Object}}Gid(objmodel.GidCompose(nil, {{.Object}}GidTypeTag, objmodel.GidGenerationLast-1, 0)))
		manager.{{.Object}}AllocateFon()
	}, "on a full manager"},
	"init holding objects": {func(manager *{{.Object}}Mng) {
		manager.{{.Object}}AllocateFon()
		manager.{{.Object}}MngInitializeFon(manager.{{.Object}}MngRunInvariant, 1, false)
	}, "MngInit on a manager holding 1 objects"},
	"teardown holding objects": {func(manager *{{.Object}}Mng) {
		manager.{{.Object}}AllocateFon()
		manager.{{.Object}}MngArraysReleaseFon()
	}, "invariant violated"},
}

func TestUnreachableAssert{{.Object}}MngAsserts(t *testing.T) {
	for name, testCase := range {{.Object}}MngTestAsserts {
		t.Run(name, func(t *testing.T) {
			run := &assert.RunInvariantState{}
			objmodelTestRunInvariant(t, run, testCase.want, func() {
				var manager {{.Object}}Mng
				manager.{{.Object}}MngInitializeFon(run, 1, false)
				testCase.run(&manager)
			})
		})
	}
}
{{end}}
`
