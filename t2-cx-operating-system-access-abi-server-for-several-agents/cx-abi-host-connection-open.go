package cxabihostserver

import "net"

// cxAbiHostConnectionOpen is the event that an agent with a key of the caller connected.
type cxAbiHostConnectionOpen struct {
	cxAbiHostConnectionOpenTcpSocket  net.Conn
	cxAbiHostConnectionOpenAgentIndex int
	// cxAbiHostConnectionOpenGid takes the gid of the connection, CxAbiHostConnectionGidNil
	// when the agent has a live one.
	cxAbiHostConnectionOpenGid chan CxAbiHostConnectionGid
	// cxAbiHostConnectionOpenCommandRoom has one element for each command that is taken and
	// whose output is not sent.
	cxAbiHostConnectionOpenCommandRoom chan struct{}
}
