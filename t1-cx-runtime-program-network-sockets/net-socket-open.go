//go:build !js

// VIOLATION HOST-049: N, opens sockets of the host, no permission limits the address. cx-host-abi.tcp-socket_dial
// replaces it.

package networkbatch

import (
	"net"
	"time"
)

// netTCPListenerOpen opens a TCP listener on address.
func netTCPListenerOpen(address string) (net.Listener, error) {
	return net.Listen("tcp", address)
}

// netTCPStreamOpen connects to address over TCP.
func netTCPStreamOpen(address string) (net.Conn, error) {
	dialer := net.Dialer{Timeout: netDialTimeoutSeconds * time.Second}
	return dialer.Dial("tcp", address)
}
