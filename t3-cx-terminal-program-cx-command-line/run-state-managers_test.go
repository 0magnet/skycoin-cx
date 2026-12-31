package cx

import (
	"testing"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	cipherstate "github.com/skycoin/skycoin-cx/t0-cx-runtime-cipher-hash-states-in-use"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	fileopcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-os-file-and-osproc-opcodes"
	cxabihostserver "github.com/skycoin/skycoin-cx/t2-cx-operating-system-access-abi-server-for-several-agents"
)

// runManagerTest calls one manager with a limit with gids of any type.
type runManagerTest struct {
	objectTypeName     valuetypes.CXTypeName
	typeNumber         uint8
	objectCountMaximum int
	create             func() int64
	find               func(gid int64) bool
	remove             func(gid int64) bool
	generationSet      func(generation uint32, index uint32) int64
}

// The managers with a limit of docs/ObjectModel.md keep its rules.
func TestFunctionalRunManagers(t *testing.T) {
	hashStates, commandRuns := &cipherstate.HashStateMng{}, &fileopcodes.CommandRunMng{}
	hostStates, connections := cxabi.CxAbiHostStateMngMake(3), cxabihostserver.CxAbiHostConnectionMngMake(2)
	for _, manager := range []runManagerTest{
		{
			"HashState", cipherstate.HashStateGidTypeNumber, 64,
			func() int64 { return int64(hashStates.HashStateCreate()) },
			func(gid int64) bool { return hashStates.HashStateFind(cipherstate.HashStateGid(gid)) != nil },
			func(gid int64) bool { return hashStates.HashStateRemove(cipherstate.HashStateGid(gid)) },
			func(generation uint32, index uint32) int64 {
				hashStates.HashStateMngGids[index] = cipherstate.HashStateGidMake(generation, index)
				return int64(hashStates.HashStateMngGids[index])
			},
		},
		{
			"CommandRun", fileopcodes.CommandRunGidTypeNumber, 16,
			func() int64 { return int64(commandRuns.CommandRunCreate()) },
			func(gid int64) bool { return commandRuns.CommandRunFind(fileopcodes.CommandRunGid(gid)) != nil },
			func(gid int64) bool { return commandRuns.CommandRunRemove(fileopcodes.CommandRunGid(gid)) },
			func(generation uint32, index uint32) int64 {
				commandRuns.CommandRunMngGids[index] = fileopcodes.CommandRunGidMake(generation, index)
				return int64(commandRuns.CommandRunMngGids[index])
			},
		},
		{
			"CxAbiHostState", cxabi.CxAbiHostStateGidTypeNumber, 3,
			func() int64 { return int64(hostStates.CxAbiHostStateCreate()) },
			func(gid int64) bool { return hostStates.CxAbiHostStateFind(cxabi.CxAbiHostStateGid(gid)) != nil },
			func(gid int64) bool { return hostStates.CxAbiHostStateRemove(cxabi.CxAbiHostStateGid(gid)) },
			func(generation uint32, index uint32) int64 {
				hostStates.CxAbiHostStateMngGids[index] = cxabi.CxAbiHostStateGidMake(generation, index)
				return int64(hostStates.CxAbiHostStateMngGids[index])
			},
		},
		{
			"CxAbiHostConnection", cxabihostserver.CxAbiHostConnectionGidTypeNumber, 2,
			func() int64 { return int64(connections.CxAbiHostConnectionCreate()) },
			func(gid int64) bool {
				return connections.CxAbiHostConnectionFind(cxabihostserver.CxAbiHostConnectionGid(gid)) != nil
			},
			func(gid int64) bool {
				return connections.CxAbiHostConnectionRemove(cxabihostserver.CxAbiHostConnectionGid(gid))
			},
			func(generation uint32, index uint32) int64 {
				connections.CxAbiHostConnectionMngGids[index] = cxabihostserver.CxAbiHostConnectionGidMake(generation, index)
				return int64(connections.CxAbiHostConnectionMngGids[index])
			},
		},
	} {
		t.Run(string(manager.objectTypeName), func(t *testing.T) { runManagerTestCheck(t, manager) })
	}
}

func runManagerTestCheck(t *testing.T, manager runManagerTest) {
	if manager.find(0) || manager.remove(0) {
		t.Error("gid 0 names an object")
	}
	for index := range int64(manager.objectCountMaximum) {
		if gid := manager.create(); gid != int64(manager.typeNumber)<<56|1<<32|index || !manager.find(gid) {
			t.Fatalf("object %d has gid %#x", index, gid)
		}
	}
	if gid := manager.create(); gid != 0 {
		t.Errorf("a full manager gives gid %#x", gid)
	}
	first := int64(manager.typeNumber)<<56 | 1<<32
	for _, other := range []int64{-1, first ^ 1<<56, first + int64(manager.objectCountMaximum), first + 1<<32} {
		if manager.find(other) || manager.remove(other) {
			t.Errorf("gid %#x names an object", other)
		}
	}
	// The lowest free place comes first, not the one that was removed last.
	if !manager.remove(first) || !manager.remove(first+1) || manager.remove(first) {
		t.Error("each object can be removed once")
	}
	if gid := manager.create(); gid != first+1<<32 || manager.find(first) || !manager.find(gid) {
		t.Errorf("the next gid is %#x", gid)
	}
	if last := manager.generationSet(0x00FFFFFE, 0); !manager.remove(last) || manager.find(last+1<<32) {
		t.Error("the object is not removed")
	}
	if gid := manager.create(); uint32(gid) != 1 {
		t.Errorf("gid %#x uses a place whose generations are used up", gid)
	}
}
