package cxabihostserver

// CxAbiHostConnectionMngMake returns a manager with room for objectCountMaximum connections.
func CxAbiHostConnectionMngMake(objectCountMaximum int) CxAbiHostConnectionMng {
	return CxAbiHostConnectionMng{
		CxAbiHostConnectionMngObjects: make([]*CxAbiHostConnection, objectCountMaximum),
		CxAbiHostConnectionMngGids:    make([]CxAbiHostConnectionGid, objectCountMaximum),
	}
}

// CxAbiHostConnectionAgentConnectedCheck reports whether the agent has a connection.
func (mng *CxAbiHostConnectionMng) CxAbiHostConnectionAgentConnectedCheck(agentIndex int) bool {
	for _, connection := range mng.CxAbiHostConnectionMngObjects {
		if connection != nil && connection.CxAbiHostConnectionAgentIndex == agentIndex {
			return true
		}
	}
	return false
}

// CxAbiHostConnectionReadGids returns the gids of all connections.
func (mng *CxAbiHostConnectionMng) CxAbiHostConnectionReadGids() []CxAbiHostConnectionGid {
	var gids []CxAbiHostConnectionGid
	for index, connection := range mng.CxAbiHostConnectionMngObjects {
		if connection != nil {
			gids = append(gids, mng.CxAbiHostConnectionMngGids[index])
		}
	}
	return gids
}
