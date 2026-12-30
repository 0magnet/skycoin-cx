package networkbatch

import (
	"net/netip"
)

// NetSocketEvent is one entry of the visible batch.
type NetSocketEvent struct {
	NetSocketEventSocketIndex int32
	NetSocketEventTrigger     NetTrigger
	NetSocketEventDetail      int32
	// NetSocketEventPeer is the UDP peer of a data entry, 0 otherwise.
	NetSocketEventPeer int32

	entrySocket    *netSocket
	entryOffset    int32
	entrySizeBytes int32
	entryPayload   []byte
	entryAddress   netip.AddrPort
}
