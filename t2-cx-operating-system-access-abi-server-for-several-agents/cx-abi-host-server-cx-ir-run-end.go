package cxabihostserver

import cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"

// cxAbiHostServerCxIrRunEnd is the event that the run in one environment ended.
type cxAbiHostServerCxIrRunEnd struct {
	cxAbiHostServerCxIrRunEndHostStateGid cxabi.CxAbiHostStateGid
	cxAbiHostServerCxIrRunEndExitCode     int
}
