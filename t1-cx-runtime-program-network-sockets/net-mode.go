package networkbatch

// NetMode says where the batches come from.
type NetMode int

const (
	// NetModeLive reads sockets.
	NetModeLive NetMode = iota
	// NetModeCommandOutputFileWrite reads sockets and writes every batch to the replay
	// record.
	NetModeCommandOutputFileWrite
	// NetModeCommandOutputFileRead reads the batches from the replay record and opens no
	// socket.
	NetModeCommandOutputFileRead
)
