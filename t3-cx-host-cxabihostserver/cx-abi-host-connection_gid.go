package cxabihostserver

import (
	gidtag "github.com/skycoin/skycoin-cx/t0-cx-core-gidtag"
)

// CxAbiHostConnectionGid names one CxAbiHostConnection, see docs/ObjectModel.md.
type CxAbiHostConnectionGid int64

// CxAbiHostConnectionGidNil names no connection.
const (
	CxAbiHostConnectionGidTypeTag uint8                  = gidtag.CxAbiHostConnection
	CxAbiHostConnectionGidNil     CxAbiHostConnectionGid = 0
)
