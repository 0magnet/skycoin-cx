package cxabihostserver

import (
	"net"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
)

// CxAbiHostConnection is one agent that is connected. CxAbiHostConnectionMng owns it.
type CxAbiHostConnection struct {
	// CxAbiHostConnectionTcpSocket holds the socket file descriptor. Go never blocks a
	// thread on it.
	CxAbiHostConnectionTcpSocket net.Conn
	// CxAbiHostConnectionAgentIndex is the position of the key of the agent in the options.
	CxAbiHostConnectionAgentIndex int
	// CxAbiHostConnectionHostStateGids are the environments that the agent may use.
	CxAbiHostConnectionHostStateGids []cxabi.CxAbiHostStateGid
	// cxAbiHostConnectionOutputs has room for the output of every command that is taken,
	// so the server never waits for an agent that does not read.
	cxAbiHostConnectionOutputs chan cxabi.CxAbiCommandStructBytes
}
