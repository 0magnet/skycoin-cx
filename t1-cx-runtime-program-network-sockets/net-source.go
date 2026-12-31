package networkbatch

import hostpath "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-validated-host-paths"

// NetSource is where a net run takes its batches from, the sockets when it is
// zero. cx --net-record and --net-replay set it, and CX_NET_REPLAY in a built
// program.
type NetSource struct {
	NetSourceMode       NetMode
	NetSourceRecordFile hostpath.NetCommandOutputFile
}
