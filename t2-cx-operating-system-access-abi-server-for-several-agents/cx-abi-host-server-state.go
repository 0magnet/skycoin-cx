// Package cxabihostserver runs the CX code of several agents in one operating system
// process, each environment in its own CxAbiHostState, docs/CxAbiHostServer.md. A command of
// the CX code stays a function call. TCP on 127.0.0.1 carries only the commands of the server.
package cxabihostserver

import (
	"context"
	"errors"
	"net"
	"runtime/debug"
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
)

// CxAbiHostServerState is all state of the server. One goroutine changes it and waits for
// nothing but the next event.
type CxAbiHostServerState struct {
	cxAbiHostServerStateOptions     CxAbiHostServerOptions
	cxAbiHostServerStateHostStates  *cxabi.CxAbiHostStateMng
	cxAbiHostServerStateConnections CxAbiHostConnectionMng
	// cxAbiHostServerStateCxIrRuns has the last run of the environment in the same slot.
	cxAbiHostServerStateCxIrRuns []cxAbiHostServerCxIrRun
	// cxAbiHostServerStateRunningCount counts the runs that have started and not ended.
	cxAbiHostServerStateRunningCount int
	// cxAbiHostServerStateTurnQueue keeps one processor free for the goroutines of the server.
	cxAbiHostServerStateTurnQueue *CxIrRunTurnQueue
	// cxAbiHostServerStateMemoryReturn fires a while after the end of the last run.
	cxAbiHostServerStateMemoryReturn *time.Timer

	cxAbiHostServerStateConnectionOpens    chan cxAbiHostConnectionOpen
	cxAbiHostServerStateConnectionCommands chan cxAbiHostConnectionCommand
	cxAbiHostServerStateCxIrRunEnds        chan cxAbiHostServerCxIrRunEnd
	// cxAbiHostServerStateEnd closes when no event is taken any more.
	cxAbiHostServerStateEnd chan struct{}
}

// CxAbiHostServerStateMakeFof returns the state of a server without connections and
// environments. It serves one listener once.
func CxAbiHostServerStateMakeFof(options CxAbiHostServerOptions) *CxAbiHostServerState {
	if options.CxAbiHostServerOptionsCommandStructByteCountMaximum <= 0 {
		options.CxAbiHostServerOptionsCommandStructByteCountMaximum = CxAbiHostServerCommandStructByteCountMaximumDefault
	}
	if options.CxAbiHostServerOptionsPrintedByteCountMaximum <= 0 {
		options.CxAbiHostServerOptionsPrintedByteCountMaximum = CxAbiHostServerPrintedByteCountMaximumDefault
	}
	memoryReturn := time.NewTimer(CxAbiHostServerMemoryReturnDelayMilliseconds * time.Millisecond)
	memoryReturn.Stop()
	return &CxAbiHostServerState{
		cxAbiHostServerStateMemoryReturn:       memoryReturn,
		cxAbiHostServerStateTurnQueue:          CxIrRunTurnQueueMake(),
		cxAbiHostServerStateOptions:            options,
		cxAbiHostServerStateHostStates:         cxabi.CxAbiHostStateMngMake(options.CxAbiHostServerOptionsHostStateCountMaximum),
		cxAbiHostServerStateConnections:        CxAbiHostConnectionMngMake(len(options.CxAbiHostServerOptionsAgentKeys)),
		cxAbiHostServerStateCxIrRuns:           make([]cxAbiHostServerCxIrRun, options.CxAbiHostServerOptionsHostStateCountMaximum),
		cxAbiHostServerStateConnectionOpens:    make(chan cxAbiHostConnectionOpen),
		cxAbiHostServerStateConnectionCommands: make(chan cxAbiHostConnectionCommand),
		cxAbiHostServerStateCxIrRunEnds:        make(chan cxAbiHostServerCxIrRunEnd, options.CxAbiHostServerOptionsHostStateCountMaximum),
		cxAbiHostServerStateEnd:                make(chan struct{}),
	}
}

// ErrCxAbiHostServerAddressNotLoopback is a listener that other computers can reach.
var ErrCxAbiHostServerAddressNotLoopback = errors.New("the server listens only on a TCP address of this computer, such as 127.0.0.1")

// CxAbiHostServerStateListenerServeFon serves the agents that connect to listener until stop
// is done. Then it stops every run, waits for their ends and removes every environment.
func (server *CxAbiHostServerState) CxAbiHostServerStateListenerServeFon(stop context.Context, listener net.Listener) error {
	address, tcp := listener.Addr().(*net.TCPAddr)
	if !tcp || !address.IP.IsLoopback() {
		return errors.Join(ErrCxAbiHostServerAddressNotLoopback, listener.Close())
	}
	go server.cxAbiHostServerStateConnectionsAccept(stop, listener)
	for stop.Err() == nil {
		select {
		case <-stop.Done():
		case open := <-server.cxAbiHostServerStateConnectionOpens:
			open.cxAbiHostConnectionOpenGid <- server.cxAbiHostServerStateConnectionAdd(open)
		case command := <-server.cxAbiHostServerStateConnectionCommands:
			if command.cxAbiHostConnectionCommandStructBytes == nil {
				server.cxAbiHostServerStateConnectionRemove(command.cxAbiHostConnectionCommandConnectionGid)
				continue
			}
			server.cxAbiHostServerStateCommandExecute(command)
		case end := <-server.cxAbiHostServerStateCxIrRunEnds:
			server.cxAbiHostServerStateCxIrRunEnd(end)
		case <-server.cxAbiHostServerStateMemoryReturn.C:
			// This collects the memory of the whole process, so it has its own goroutine.
			go debug.FreeOSMemory()
		}
	}
	close(server.cxAbiHostServerStateEnd)
	err := listener.Close()
	for _, gid := range server.cxAbiHostServerStateConnections.CxAbiHostConnectionReadGids() {
		server.cxAbiHostServerStateConnectionRemove(gid)
	}
	for server.cxAbiHostServerStateRunningCount > 0 {
		server.cxAbiHostServerStateCxIrRunEnd(<-server.cxAbiHostServerStateCxIrRunEnds)
	}
	return err
}
