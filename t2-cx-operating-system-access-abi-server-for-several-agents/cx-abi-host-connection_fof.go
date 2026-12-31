package cxabihostserver

import (
	"slices"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
)

// CxAbiHostConnectionHostStateAllowedFof reports whether the agent may use the environment gid.
func (connection *CxAbiHostConnection) CxAbiHostConnectionHostStateAllowedFof(gid cxabi.CxAbiHostStateGid) bool {
	return gid != cxabi.CxAbiHostStateGidNil && slices.Contains(connection.CxAbiHostConnectionHostStateGids, gid)
}
