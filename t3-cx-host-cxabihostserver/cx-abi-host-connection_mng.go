package cxabihostserver

import (
	gidtag "github.com/skycoin/skycoin-cx/t0-cx-core-gidtag"
)

// CxAbiHostConnectionMng is the only place a CxAbiHostConnection is made and released.
type CxAbiHostConnectionMng struct {
	cxAbiHostConnectionMngConnections []CxAbiHostConnection
	cxAbiHostConnectionMngGenerations []uint32
	cxAbiHostConnectionMngGids        []CxAbiHostConnectionGid // gid of the live connection in each slot, else CxAbiHostConnectionGidNil
}

// CxAbiHostConnectionMngMakeFof returns a manager with room for capacity connections.
func CxAbiHostConnectionMngMakeFof(capacity int) CxAbiHostConnectionMng {
	return CxAbiHostConnectionMng{
		cxAbiHostConnectionMngConnections: make([]CxAbiHostConnection, capacity),
		cxAbiHostConnectionMngGenerations: make([]uint32, capacity),
		cxAbiHostConnectionMngGids:        make([]CxAbiHostConnectionGid, capacity),
	}
}

// CxAbiHostConnectionCreateFon returns the gid of an empty connection in the lowest free
// slot, CxAbiHostConnectionGidNil when there is none.
func (mng *CxAbiHostConnectionMng) CxAbiHostConnectionCreateFon() CxAbiHostConnectionGid {
	for index := range mng.cxAbiHostConnectionMngConnections {
		if mng.cxAbiHostConnectionMngGids[index] != CxAbiHostConnectionGidNil || mng.cxAbiHostConnectionMngGenerations[index] == gidtag.GidGenerationLast {
			continue
		}
		if mng.cxAbiHostConnectionMngGenerations[index] == 0 {
			mng.cxAbiHostConnectionMngGenerations[index] = gidtag.GidGenerationFirst
		}
		gid := CxAbiHostConnectionGid(gidtag.GidOfSlot(CxAbiHostConnectionGidTypeTag, mng.cxAbiHostConnectionMngGenerations[index], uint32(index)))
		mng.cxAbiHostConnectionMngGids[index] = gid
		return gid
	}
	return CxAbiHostConnectionGidNil
}

// CxAbiHostConnectionFindFof returns a borrowed pointer to the connection, nil when gid
// names no live one. Do not keep it after a command.
func (mng *CxAbiHostConnectionMng) CxAbiHostConnectionFindFof(gid CxAbiHostConnectionGid) *CxAbiHostConnection {
	index := gidtag.GidSlotIndex(int64(gid))
	if gid == CxAbiHostConnectionGidNil || uint64(index) >= uint64(len(mng.cxAbiHostConnectionMngGids)) || mng.cxAbiHostConnectionMngGids[index] != gid {
		return nil
	}
	return &mng.cxAbiHostConnectionMngConnections[index]
}

// CxAbiHostConnectionAgentConnectedCheckFof reports whether the agent has a live connection.
func (mng *CxAbiHostConnectionMng) CxAbiHostConnectionAgentConnectedCheckFof(agentIndex int) bool {
	for index, gid := range mng.cxAbiHostConnectionMngGids {
		if gid != CxAbiHostConnectionGidNil && mng.cxAbiHostConnectionMngConnections[index].CxAbiHostConnectionAgentIndex == agentIndex {
			return true
		}
	}
	return false
}

// CxAbiHostConnectionRemoveFon clears the connection and raises the generation of its slot.
// It returns false when gid names no live connection.
func (mng *CxAbiHostConnectionMng) CxAbiHostConnectionRemoveFon(gid CxAbiHostConnectionGid) bool {
	if mng.CxAbiHostConnectionFindFof(gid) == nil {
		return false
	}
	index := gidtag.GidSlotIndex(int64(gid))
	mng.cxAbiHostConnectionMngConnections[index] = CxAbiHostConnection{}
	mng.cxAbiHostConnectionMngGids[index] = CxAbiHostConnectionGidNil
	mng.cxAbiHostConnectionMngGenerations[index]++
	return true
}

// CxAbiHostConnectionGidsReadFof returns the gids of all live connections.
func (mng *CxAbiHostConnectionMng) CxAbiHostConnectionGidsReadFof() []CxAbiHostConnectionGid {
	var gids []CxAbiHostConnectionGid
	for _, gid := range mng.cxAbiHostConnectionMngGids {
		if gid != CxAbiHostConnectionGidNil {
			gids = append(gids, gid)
		}
	}
	return gids
}
