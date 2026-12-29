package cxabihostserver

import cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"

// cxAbiHostServerCxIrRunEnd is the event that the run in one environment ended.
type cxAbiHostServerCxIrRunEnd struct {
	cxAbiHostServerCxIrRunEndHostStateGid cxabi.CxAbiHostStateGid
	cxAbiHostServerCxIrRunEndExitCode     int
}
