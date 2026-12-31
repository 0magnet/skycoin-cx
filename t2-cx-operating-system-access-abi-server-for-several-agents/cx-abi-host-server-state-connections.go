package cxabihostserver

import (
	"context"
	"crypto/subtle"
	"encoding/binary"
	"io"
	"net"
	"slices"
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
)

const (
	// cxAbiHostConnectionCommandCountMaximum is how many commands of one agent are taken
	// before it reads an output, besides one exit code read for each environment.
	cxAbiHostConnectionCommandCountMaximum = 64
	// cxAbiHostConnectionAgentKeyWait is how long a new connection may take to send its key.
	cxAbiHostConnectionAgentKeyWait = 10 * time.Second
	// cxAbiHostServerAcceptErrorWait is the time between two tries when the system has no
	// socket left.
	cxAbiHostServerAcceptErrorWait = 100 * time.Millisecond
)

func (server *CxAbiHostServerState) cxAbiHostServerStateConnectionsAccept(stop context.Context, listener net.Listener) {
	for stop.Err() == nil {
		tcpSocket, err := listener.Accept()
		if err != nil {
			select {
			case <-server.cxAbiHostServerStateEnd:
				return
			case <-time.After(cxAbiHostServerAcceptErrorWait):
			}
			continue
		}
		go server.cxAbiHostServerStateConnectionServe(tcpSocket)
	}
}

// cxAbiHostServerStateConnectionServe reads the commands of one connection and passes them
// on as events. A connection without a key of the caller gets no connection object.
func (server *CxAbiHostServerState) cxAbiHostServerStateConnectionServe(tcpSocket net.Conn) {
	defer tcpSocket.Close() //nolint:errcheck // nothing is left to do after an error
	open := cxAbiHostConnectionOpen{
		cxAbiHostConnectionOpenTcpSocket:   tcpSocket,
		cxAbiHostConnectionOpenGid:         make(chan CxAbiHostConnectionGid, 1),
		cxAbiHostConnectionOpenCommandRoom: make(chan struct{}, cxAbiHostConnectionCommandCountMaximum+server.cxAbiHostServerStateOptions.CxAbiHostServerOptionsHostStateCountMaximum),
	}
	if tcpSocket.SetReadDeadline(time.Now().Add(cxAbiHostConnectionAgentKeyWait)) != nil {
		return
	}
	command, err := cxAbiHostConnectionCommandStructRead(tcpSocket, CxAbiHostServerAgentIdentifyByAgentKeyInputAgentKeyBytesOffset+CxAbiHostServerAgentKeySizeBytes)
	if err != nil || tcpSocket.SetReadDeadline(time.Time{}) != nil {
		return
	}
	commandError := cxabi.CxAbiCommandStructErrorCodeAgentKeyInvalid
	gid := CxAbiHostConnectionGidNil
	if open.cxAbiHostConnectionOpenAgentIndex = server.cxAbiHostServerStateAgentIndexFind(command); open.cxAbiHostConnectionOpenAgentIndex >= 0 {
		select {
		case server.cxAbiHostServerStateConnectionOpens <- open:
			gid = <-open.cxAbiHostConnectionOpenGid
		case <-server.cxAbiHostServerStateEnd:
			return
		}
		commandError = cxabi.CxAbiCommandStructErrorCodeAgentConnected
	}
	if gid == CxAbiHostConnectionGidNil {
		command.CxAbiCommandStructErrorCodeWriteFon(commandError)
		tcpSocket.Write(command) //nolint:errcheck // the connection ends anyway
		return
	}
	// The output of the key goes the same way as the others, so it stays the first.
	for command != nil {
		open.cxAbiHostConnectionOpenCommandRoom <- struct{}{}
		if !server.cxAbiHostServerStateConnectionCommandSend(gid, command) {
			return
		}
		if command, err = cxAbiHostConnectionCommandStructRead(tcpSocket, server.cxAbiHostServerStateOptions.CxAbiHostServerOptionsCommandStructByteCountMaximum); err != nil {
			command = nil
		}
	}
	server.cxAbiHostServerStateConnectionCommandSend(gid, nil)
}

// cxAbiHostServerStateConnectionCommandSend returns false when the server has ended.
func (server *CxAbiHostServerState) cxAbiHostServerStateConnectionCommandSend(gid CxAbiHostConnectionGid, command cxabi.CxAbiCommandStructBytes) bool {
	select {
	case server.cxAbiHostServerStateConnectionCommands <- cxAbiHostConnectionCommand{gid, command}:
		return true
	case <-server.cxAbiHostServerStateEnd:
		return false
	}
}

// cxAbiHostServerStateAgentIndexFind returns the position of the key in command, -1 for
// another command or key. The time it takes does not depend on the key.
func (server *CxAbiHostServerState) cxAbiHostServerStateAgentIndexFind(command cxabi.CxAbiCommandStructBytes) int {
	agentIndex := -1
	if command.CxAbiCommandStructTypeCodeReadFof() != CxAbiHostServerCommandStructTypeCodeAgentIdentifyByAgentKey || len(command) != CxAbiHostServerAgentIdentifyByAgentKeyInputAgentKeyBytesOffset+CxAbiHostServerAgentKeySizeBytes || command.CxAbiCommandStructFieldReadFof(CxAbiHostServerAgentIdentifyByAgentKeyInputAgentKeyByteCountOffset) != CxAbiHostServerAgentKeySizeBytes {
		return agentIndex
	}
	for index := range server.cxAbiHostServerStateOptions.CxAbiHostServerOptionsAgentKeys {
		if subtle.ConstantTimeCompare(server.cxAbiHostServerStateOptions.CxAbiHostServerOptionsAgentKeys[index][:], command[CxAbiHostServerAgentIdentifyByAgentKeyInputAgentKeyBytesOffset:]) == 1 {
			agentIndex = index
		}
	}
	return agentIndex
}

// cxAbiHostConnectionCommandStructRead reads one struct of at most byteCountMaximum bytes.
func cxAbiHostConnectionCommandStructRead(tcpSocket io.Reader, byteCountMaximum int) (cxabi.CxAbiCommandStructBytes, error) {
	var header [cxabi.CxAbiCommandStructHeaderSizeBytes]byte
	if _, err := io.ReadFull(tcpSocket, header[:]); err != nil {
		return nil, err
	}
	byteCount := binary.LittleEndian.Uint32(header[cxabi.CxAbiCommandStructHeaderCommandStructByteCountOffset:])
	if byteCount < cxabi.CxAbiCommandStructHeaderSizeBytes || uint64(byteCount) > uint64(byteCountMaximum) || byteCount%cxabi.CxAbiCommandStructFieldSizeBytes != 0 {
		return nil, io.ErrShortBuffer
	}
	command := make(cxabi.CxAbiCommandStructBytes, byteCount)
	copy(command, header[:])
	_, err := io.ReadFull(tcpSocket, command[len(header):])
	return command, err
}

// cxAbiHostConnectionOutputsWrite sends the outputs of one connection. After an error it
// drops the rest, and the reader of the connection ends too.
func cxAbiHostConnectionOutputsWrite(open cxAbiHostConnectionOpen, outputs <-chan cxabi.CxAbiCommandStructBytes) {
	var err error
	for output := range outputs {
		if err == nil {
			if _, err = open.cxAbiHostConnectionOpenTcpSocket.Write(output); err != nil {
				open.cxAbiHostConnectionOpenTcpSocket.Close() //nolint:errcheck // the write error is the first one
			}
		}
		<-open.cxAbiHostConnectionOpenCommandRoom
	}
}

// cxAbiHostServerStateConnectionAdd makes the connection of an agent that has none.
func (server *CxAbiHostServerState) cxAbiHostServerStateConnectionAdd(open cxAbiHostConnectionOpen) CxAbiHostConnectionGid {
	if server.cxAbiHostServerStateConnections.CxAbiHostConnectionAgentConnectedCheck(open.cxAbiHostConnectionOpenAgentIndex) {
		return CxAbiHostConnectionGidNil
	}
	gid := server.cxAbiHostServerStateConnections.CxAbiHostConnectionCreate()
	connection := server.cxAbiHostServerStateConnections.CxAbiHostConnectionFind(gid)
	if connection == nil {
		return CxAbiHostConnectionGidNil
	}
	outputs := make(chan cxabi.CxAbiCommandStructBytes, cap(open.cxAbiHostConnectionOpenCommandRoom))
	*connection = CxAbiHostConnection{CxAbiHostConnectionTcpSocket: open.cxAbiHostConnectionOpenTcpSocket, CxAbiHostConnectionAgentIndex: open.cxAbiHostConnectionOpenAgentIndex, cxAbiHostConnectionOutputs: outputs}
	go cxAbiHostConnectionOutputsWrite(open, outputs)
	return gid
}

// cxAbiHostServerStateConnectionRemove ends the connection and removes its environments.
func (server *CxAbiHostServerState) cxAbiHostServerStateConnectionRemove(gid CxAbiHostConnectionGid) {
	connection := server.cxAbiHostServerStateConnections.CxAbiHostConnectionFind(gid)
	if connection == nil {
		return
	}
	for _, hostStateGid := range slices.Clone(connection.CxAbiHostConnectionHostStateGids) {
		server.cxAbiHostServerStateHostStateRemove(connection, hostStateGid)
	}
	connection.CxAbiHostConnectionTcpSocket.Close() //nolint:errcheck // the agent may have closed it
	close(connection.cxAbiHostConnectionOutputs)
	server.cxAbiHostServerStateConnections.CxAbiHostConnectionRemove(gid)
}
