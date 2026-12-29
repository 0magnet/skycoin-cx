package cxabihostserver

import cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"

// cxAbiHostConnectionCommand is the event that a whole command struct arrived, or with
// nil bytes that the connection ended.
type cxAbiHostConnectionCommand struct {
	cxAbiHostConnectionCommandConnectionGid CxAbiHostConnectionGid
	cxAbiHostConnectionCommandStructBytes   cxabi.CxAbiCommandStructBytes
}
