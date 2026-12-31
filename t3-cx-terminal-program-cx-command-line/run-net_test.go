package cx

import (
	"io"
	"net"
	"runtime/debug"
	"strconv"
	"testing"
	"time"

	hostpath "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-validated-host-paths"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	networkbatch "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-network-sockets"
	minimumpackages "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-registration-of-minimum-packages"
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
	vm "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program-virtual-machine"
	interpreter "github.com/skycoin/skycoin-cx/t2-cx-runtime-syntax-tree-interpreter"
	programrun "github.com/skycoin/skycoin-cx/t3-cx-terminal-program-virtual-machine-or-interpreter-choice"
)

// runNetSource updates, reads every data entry and writes one byte back, on
// the sockets the test opened before the run.
const runNetSource = `package main

import "sys/net"

var buffer [64]ui8

func main() { global buffer
	var count i32
	var handle i32
	var trigger i32
	var message i32
	var detail i32
	var length i32
	var queued i32
	var clock i64
	var i i32
	var update i32
	for update = 0; update < 10; update++ {
		count = net.SocketsSendQueuedBytesAndCollectEvents(0)
		for i = 0; i < count; i++ {
			handle, trigger, message, detail = net.SocketEventBatchReadNextEvent()
			if trigger == net.TriggerData {
				length = net.SocketEventReadBytes(handle, message, buffer, 0)
				queued = net.SocketSendQueueAppendBytes(handle, buffer, 1)
			}
		}
		count = net.SocketEventBatchCountUnreadEvents()
		clock = net.SocketEventBatchReadTimeInMilliseconds()
	}
}
`

// runNetPeers starts a live run with count connections from the program
// side to plain Go peers on loopback and returns its net library and the peers.
func runNetPeers(t *testing.T, count int) (*networkbatch.NetState, []net.Conn) {
	t.Helper()
	netState, err := networkbatch.NetRunStart(networkbatch.NetModeLive, hostpath.NetCommandOutputFile{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(netState.NetRunStop)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	address := listener.Addr().(*net.TCPAddr)
	for i := 0; i < count; i++ {
		netState.NetTCPDial([]byte(net.JoinHostPort("127.0.0.1", strconv.Itoa(address.Port))))
	}
	var peers []net.Conn
	for len(peers) < count {
		peer, err := listener.Accept()
		if err != nil {
			t.Fatal(err)
		}
		peers = append(peers, peer)
	}
	connected := 0
	deadline := time.Now().Add(5 * time.Second)
	for connected < count && time.Now().Before(deadline) {
		netState.NetSocketEventBatchUpdateFon(20)
		for {
			_, trigger, _, _ := netState.NetReadyNext()
			if trigger == networkbatch.NetTriggerNone {
				break
			}
			if trigger == networkbatch.NetTriggerConnected {
				connected++
			}
		}
	}
	if connected != count {
		t.Fatalf("%d of %d connected", connected, count)
	}
	return netState, peers
}

// runNetSend makes every peer send a few bytes and waits until they wait for
// the next update.
func runNetSend(netState *networkbatch.NetState, peers []net.Conn, payload []byte) {
	for _, peer := range peers {
		peer.Write(payload)
	}
	deadline := time.Now().Add(5 * time.Second)
	for netState.NetArrivalsPending() < len(peers) && time.Now().Before(deadline) {
		time.Sleep(50 * time.Microsecond)
	}
}

// runNetEchoed fails unless every peer received the bytes the program wrote
// back.
func runNetEchoed(t *testing.T, peers []net.Conn) {
	t.Helper()
	for _, peer := range peers {
		peer.SetReadDeadline(time.Now().Add(5 * time.Second))
		var echoed [1]byte
		if _, err := io.ReadFull(peer, echoed[:]); err != nil {
			t.Fatalf("the program wrote nothing back: %v", err)
		}
	}
}

// TestFunctionalRunNetAllocs fails when an update, a ready read, a read or a write of
// the net library allocates Go memory on the old loop (#407, #508).
func TestFunctionalRunNetAllocs(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	initProgram(compileState)
	netState, peers := runNetPeers(t, 4)
	const runs = 3
	var compiled []*ast.CXProgram
	for i := 0; i <= runs; i++ {
		compileRunProgram(t, compileState, runBenchProgram{name: "net", source: runNetSource})
		compileState.CxCompileStateAst.ProgramLibrariesEnabled[opcodetable.LibraryCodeNet] = true
		minimumpackages.LibrariesEnabledResolve(compileState.CxCompileStateAst)
		compileState.CxCompileStateAst.ProgramRun.CxIrRunNet = netState
		interpreter.RunPrepare(compileState.CxCompileStateAst)
		compiled = append(compiled, compileState.CxCompileStateAst)
	}
	payload := []byte("ab")
	next := 0
	allocs := testing.AllocsPerRun(runs, func() {
		runNetSend(netState, peers, payload)
		if err := interpreter.RunCompiled(compiled[next], 0, nil); err != nil {
			t.Fatal(err)
		}
		next++
	})
	runNetEchoed(t, peers)
	if allocs != 0 {
		t.Errorf("%.0f allocations per run, want 0", allocs)
	}
}

// TestFunctionalRunVmNetAllocs is TestFunctionalRunNetAllocs on vm, which must lower the program.
func TestFunctionalRunVmNetAllocs(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	initProgram(compileState)
	netState, peers := runNetPeers(t, 4)
	compileRunProgram(t, compileState, runBenchProgram{name: "net", source: runNetSource})
	compileState.CxCompileStateAst.ProgramLibrariesEnabled[opcodetable.LibraryCodeNet] = true
	minimumpackages.LibrariesEnabledResolve(compileState.CxCompileStateAst)
	image, _, outside := programrun.ExecutorLower(compileState.CxCompileStateAst)
	if outside != "" {
		t.Fatalf("does not lower: %s", outside)
	}
	machine := vm.CxIrVirtualMachineMakeFof(&image, programrun.ExecutorOutputSizeBytes)
	machine.CxIrVirtualMachineNet = netState
	payload := []byte("ab")
	allocs := testing.AllocsPerRun(3, func() {
		runNetSend(netState, peers, payload)
		machine.CxIrVirtualMachineResetFon()
		if stop := machine.CxIrVirtualMachineFunctionExecuteFon(image.CxIrImageEntryMain, 0); stop != vm.CxIrRunStopCodeReturn {
			t.Fatalf("stop %d", stop)
		}
	})
	runNetEchoed(t, peers)
	if allocs != 0 {
		t.Errorf("%.0f allocations per run, want 0", allocs)
	}
}
