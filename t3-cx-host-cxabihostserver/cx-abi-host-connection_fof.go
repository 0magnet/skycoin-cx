package cxabihostserver

import (
	"slices"

	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
)

// CxAbiHostConnectionHostStateAllowedFof reports whether the agent may use the environment gid.
func (connection *CxAbiHostConnection) CxAbiHostConnectionHostStateAllowedFof(gid cxabi.CxAbiHostStateGid) bool {
	return gid != cxabi.CxAbiHostStateGidNil && slices.Contains(connection.CxAbiHostConnectionHostStateGids, gid)
}
