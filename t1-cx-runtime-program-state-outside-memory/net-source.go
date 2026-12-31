//go:build !cxcore || cxcorelibrarynet

package runstate

import networkbatch "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-network-sockets"

// NetSource is where the net library of one run takes its batches from.
// VIOLATION HOST-147: H, the run state names a record file of the host. It moves to a host package.
type NetSource = networkbatch.NetSource
