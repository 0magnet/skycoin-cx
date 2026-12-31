package cxabihostserver

import (
	"bytes"
	"context"
	"net"
	"reflect"
	"strings"
	"testing"
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
)

// serverTestCxIrRunExecute stands for the compiler and executor. The source "wait" runs
// until its stop, "flood" prints for ever, and any other source is printed.
func serverTestCxIrRunExecute(input CxAbiHostServerCxIrRunInput) int {
	switch source := string(input.CxAbiHostServerCxIrRunInputCxSource); source {
	case "wait":
		<-input.CxAbiHostServerCxIrRunInputStop.Done()
		return 9
	case "flood":
		for input.CxAbiHostServerCxIrRunInputStop.Err() == nil {
			input.CxAbiHostServerCxIrRunInputPrintedWriter.Write([]byte("0123456789")) //nolint:errcheck // the server stops a run that prints too much
		}
		return 9
	default:
		input.CxAbiHostServerCxIrRunInputPrintedWriter.Write([]byte(source)) //nolint:errcheck // the server stops a run that prints too much
		return len(source)
	}
}

func serverTestStart(t *testing.T, hostStateCountMaximum int) (net.Addr, []CxAbiHostServerAgentKey, *CxAbiHostServerState, func()) {
	t.Helper()
	keys := []CxAbiHostServerAgentKey{{1}, {2}, {3}}
	server := CxAbiHostServerStateMakeFof(CxAbiHostServerOptions{
		CxAbiHostServerOptionsAgentKeys:               keys,
		CxAbiHostServerOptionsHostStateCountMaximum:   hostStateCountMaximum,
		CxAbiHostServerOptionsPrintedByteCountMaximum: 1000,
		CxAbiHostServerOptionsCxIrRunExecute:          serverTestCxIrRunExecute,
	})
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	stop, cancel := context.WithCancel(context.Background())
	ended := make(chan error, 1)
	go func() { ended <- server.CxAbiHostServerStateListenerServeFon(stop, listener) }()
	end := func() {
		t.Helper()
		cancel()
		select {
		case err := <-ended:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(30 * time.Second):
			t.Fatal("the server does not end")
		}
		ended <- nil
	}
	t.Cleanup(end)
	return listener.Addr(), keys, server, end
}

// Every offset is the position of its field in the definition table.
func TestFunctionalServerCommandStructOffsets(t *testing.T) {
	wants := [][]int{
		{CxAbiHostServerAgentIdentifyByAgentKeyInputAgentKeyByteCountOffset, CxAbiHostServerAgentIdentifyByAgentKeyInputAgentKeyBytesOffset},
		{CxAbiHostServerHostStateCreateInputRandomNumberGeneratorSeedOffset, CxAbiHostServerHostStateCreateInputClockWallStartNanosecondsSince1970UtcOffset, CxAbiHostServerHostStateCreateOutputHostStateGidOffset},
		{CxAbiHostServerHostStateRemoveInputHostStateGidOffset},
		{CxAbiHostServerCxIrRunStartFromCxSourceInputHostStateGidOffset, CxAbiHostServerCxIrRunStartFromCxSourceInputCxSourceByteCountOffset, CxAbiHostServerCxIrRunStartFromCxSourceInputCxSourceBytesOffset},
		{CxAbiHostServerCxIrRunWaitForExitCodeInputHostStateGidOffset, CxAbiHostServerCxIrRunWaitForExitCodeOutputCxIrRunExitCodeOffset},
		{CxAbiHostServerCxIrRunReadPrintedBytesInputHostStateGidOffset, CxAbiHostServerCxIrRunReadPrintedBytesInputCxIrRunPrintedFirstByteOffsetFromRunOutputStartOffset, CxAbiHostServerCxIrRunReadPrintedBytesInputCxIrRunPrintedByteCountToReadOffset, CxAbiHostServerCxIrRunReadPrintedBytesOutputCxIrRunPrintedByteCountReadOffset, CxAbiHostServerCxIrRunReadPrintedBytesOutputCxIrRunPrintedBytesReadOffset},
		{CxAbiHostServerCxIrRunStopInputHostStateGidOffset},
	}
	for index, definition := range CxAbiHostServerCommandStructDefinitionTable {
		var offsets []int
		for offset := cxabi.CxAbiCommandStructHeaderSizeBytes; offset < cxAbiHostServerCommandStructFixedSizeBytesReadFof(definition); offset += cxabi.CxAbiCommandStructFieldSizeBytes {
			offsets = append(offsets, offset)
		}
		if definition.CxAbiCommandStructDefinitionTypeCode.CxAbiCommandStructTypeCodeVariableSizeCheckFof() {
			offsets = append(offsets, cxAbiHostServerCommandStructFixedSizeBytesReadFof(definition))
		}
		if !reflect.DeepEqual(offsets, wants[index]) {
			t.Errorf("%s has the offsets %v, want %v", definition.CxAbiCommandStructDefinitionNameText, offsets, wants[index])
		}
		if cxabi.CxAbiCommandStructDefinitionFindFof(definition.CxAbiCommandStructDefinitionTypeCode) != nil {
			t.Errorf("CX code has the command %s", definition.CxAbiCommandStructDefinitionNameText)
		}
	}
}

// A wrong key, another first command and a second connection of one agent are refused.
func TestFunctionalServerAgentKey(t *testing.T) {
	address, keys, _, _ := serverTestStart(t, 1)
	first, commandError := serverTestAgentConnect(t, address, keys[0])
	if commandError != cxabi.CxAbiCommandStructErrorCodeNone {
		t.Fatalf("the key gives error %d", commandError)
	}
	if _, commandError = serverTestAgentConnect(t, address, CxAbiHostServerAgentKey{4}); commandError != cxabi.CxAbiCommandStructErrorCodeAgentKeyInvalid {
		t.Errorf("a wrong key gives error %d", commandError)
	}
	if _, commandError = serverTestAgentConnect(t, address, keys[0]); commandError != cxabi.CxAbiCommandStructErrorCodeAgentConnected {
		t.Errorf("a second connection gives error %d", commandError)
	}
	tcpSocket, err := net.Dial("tcp", address.String())
	if err != nil {
		t.Fatal(err)
	}
	defer tcpSocket.Close() //nolint:errcheck // the test is over
	agent := &serverTestAgent{tcpSocket}
	agent.serverTestAgentErrorCheck(t, cxabi.CxAbiCommandStructErrorCodeAgentKeyInvalid, CxAbiHostServerCommandStructTypeCodeHostStateCreate, nil, 1, 1)
	first.serverTestAgentHostStateCreate(t)
	first.serverTestAgentErrorCheck(t, cxabi.CxAbiCommandStructErrorCodeAgentKeyInvalid, CxAbiHostServerCommandStructTypeCodeAgentIdentifyByAgentKey, make([]byte, 32), 32)
}

// An agent gets error 19 for every command with a gid of another agent, and the
// environment of the other one stays as it is.
func TestFunctionalServerHostStateAllowed(t *testing.T) {
	address, keys, _, _ := serverTestStart(t, 2)
	owner, _ := serverTestAgentConnect(t, address, keys[0])
	other, _ := serverTestAgentConnect(t, address, keys[1])
	gid := owner.serverTestAgentHostStateCreate(t)
	owner.serverTestAgentErrorCheck(t, cxabi.CxAbiCommandStructErrorCodeNone, CxAbiHostServerCommandStructTypeCodeCxIrRunStartFromCxSource, []byte("secret"), gid, 6)
	for index := range CxAbiHostServerCommandStructDefinitionTable[2:] {
		commandType := CxAbiHostServerCommandStructDefinitionTable[2+index].CxAbiCommandStructDefinitionTypeCode
		output := other.serverTestAgentCommandRun(t, commandType, nil, gid)
		if got := output.CxAbiCommandStructErrorCodeReadFof(); got != cxabi.CxAbiCommandStructErrorCodeHostStateGidInvalid || bytes.Contains(output, []byte("secret")) {
			t.Errorf("command %#x of the other agent gives error %d and % x", uint16(commandType), got, output)
		}
		other.serverTestAgentErrorCheck(t, cxabi.CxAbiCommandStructErrorCodeHostStateGidInvalid, commandType, nil, 0)
	}
	if output := owner.serverTestAgentCommandRun(t, CxAbiHostServerCommandStructTypeCodeCxIrRunWaitForExitCode, nil, gid); output.CxAbiCommandStructFieldReadFof(CxAbiHostServerCxIrRunWaitForExitCodeOutputCxIrRunExitCodeOffset) != 6 {
		t.Errorf("the owner gets % x", output)
	}
	owner.serverTestAgentErrorCheck(t, cxabi.CxAbiCommandStructErrorCodeNone, CxAbiHostServerCommandStructTypeCodeHostStateRemove, nil, gid)
	if again := owner.serverTestAgentHostStateCreate(t); again == gid {
		t.Error("the gid of a removed environment names a new one")
	}
	owner.serverTestAgentErrorCheck(t, cxabi.CxAbiCommandStructErrorCodeHostStateGidInvalid, CxAbiHostServerCommandStructTypeCodeCxIrRunStop, nil, gid)
}

// A read of an exit code waits for the end of the run, and the commands after it are
// executed meanwhile. The runs of one agent do not wait for each other.
func TestFunctionalServerExitCodeReadWait(t *testing.T) {
	address, keys, _, _ := serverTestStart(t, 2)
	agent, _ := serverTestAgentConnect(t, address, keys[0])
	waiting, printing := agent.serverTestAgentHostStateCreate(t), agent.serverTestAgentHostStateCreate(t)
	agent.serverTestAgentErrorCheck(t, cxabi.CxAbiCommandStructErrorCodeHostStateMngFull, CxAbiHostServerCommandStructTypeCodeHostStateCreate, nil, 1, 1)
	agent.serverTestAgentErrorCheck(t, cxabi.CxAbiCommandStructErrorCodeCxIrRunNotStarted, CxAbiHostServerCommandStructTypeCodeCxIrRunWaitForExitCode, nil, waiting)
	agent.serverTestAgentErrorCheck(t, cxabi.CxAbiCommandStructErrorCodeCxIrRunNotStarted, CxAbiHostServerCommandStructTypeCodeCxIrRunStop, nil, waiting)
	agent.serverTestAgentErrorCheck(t, cxabi.CxAbiCommandStructErrorCodeCxIrRunNotStarted, CxAbiHostServerCommandStructTypeCodeCxIrRunReadPrintedBytes, nil, waiting, 0, 10)
	agent.serverTestAgentErrorCheck(t, cxabi.CxAbiCommandStructErrorCodeNone, CxAbiHostServerCommandStructTypeCodeCxIrRunStartFromCxSource, []byte("wait"), waiting, 4)
	agent.serverTestAgentErrorCheck(t, cxabi.CxAbiCommandStructErrorCodeCxIrRunNotEnded, CxAbiHostServerCommandStructTypeCodeCxIrRunStartFromCxSource, []byte("wait"), waiting, 4)
	agent.serverTestAgentErrorCheck(t, cxabi.CxAbiCommandStructErrorCodeInputOutOfRange, CxAbiHostServerCommandStructTypeCodeCxIrRunStartFromCxSource, []byte("wait"), printing, 40)
	agent.serverTestAgentCommandSend(t, CxAbiHostServerCommandStructTypeCodeCxIrRunWaitForExitCode, nil, waiting)
	agent.serverTestAgentErrorCheck(t, cxabi.CxAbiCommandStructErrorCodeCxIrRunExitCodeReadWaiting, CxAbiHostServerCommandStructTypeCodeCxIrRunWaitForExitCode, nil, waiting)
	agent.serverTestAgentErrorCheck(t, cxabi.CxAbiCommandStructErrorCodeNone, CxAbiHostServerCommandStructTypeCodeCxIrRunStartFromCxSource, []byte("flood"), printing, 5)
	if output := agent.serverTestAgentCommandRun(t, CxAbiHostServerCommandStructTypeCodeCxIrRunWaitForExitCode, nil, printing); output.CxAbiCommandStructFieldReadFof(CxAbiHostServerCxIrRunWaitForExitCodeInputHostStateGidOffset) != printing || output.CxAbiCommandStructFieldReadFof(CxAbiHostServerCxIrRunWaitForExitCodeOutputCxIrRunExitCodeOffset) != 9 {
		t.Errorf("the run that prints too much gives % x", output)
	}
	printed := agent.serverTestAgentCommandRun(t, CxAbiHostServerCommandStructTypeCodeCxIrRunReadPrintedBytes, nil, printing, 995, 10)
	if count := printed.CxAbiCommandStructFieldReadFof(CxAbiHostServerCxIrRunReadPrintedBytesOutputCxIrRunPrintedByteCountReadOffset); count != 5 || string(printed[CxAbiHostServerCxIrRunReadPrintedBytesOutputCxIrRunPrintedBytesReadOffset:][:count]) != "56789" {
		t.Errorf("the last printed bytes are % x", printed)
	}
	agent.serverTestAgentErrorCheck(t, cxabi.CxAbiCommandStructErrorCodeInputOutOfRange, CxAbiHostServerCommandStructTypeCodeCxIrRunReadPrintedBytes, nil, printing, -1, 10)
	agent.serverTestAgentErrorCheck(t, cxabi.CxAbiCommandStructErrorCodeInputOutOfRange, CxAbiHostServerCommandStructTypeCodeCxIrRunReadPrintedBytes, nil, printing, 0, 1<<20)
	agent.serverTestAgentErrorCheck(t, cxabi.CxAbiCommandStructErrorCodeCommandUnsupported, 0x0003, nil, printing)
	// The stop and the end of the run may come back in either order.
	agent.serverTestAgentCommandSend(t, CxAbiHostServerCommandStructTypeCodeCxIrRunStop, nil, waiting)
	for range 2 {
		output := agent.serverTestAgentOutputRead(t)
		if output.CxAbiCommandStructTypeCodeReadFof() == CxAbiHostServerCommandStructTypeCodeCxIrRunWaitForExitCode && output.CxAbiCommandStructFieldReadFof(CxAbiHostServerCxIrRunWaitForExitCodeOutputCxIrRunExitCodeOffset) != 9 {
			t.Errorf("the stopped run gives % x", output)
		}
	}
}

// An agent may send many commands in one write and gets all outputs in order. One that
// reads no output does not hold up another agent.
func TestFunctionalServerAgentReadsNothing(t *testing.T) {
	address, keys, _, _ := serverTestStart(t, 3)
	silent, _ := serverTestAgentConnect(t, address, keys[0])
	gid := silent.serverTestAgentHostStateCreate(t)
	text := strings.Repeat("x", 1000)
	silent.serverTestAgentErrorCheck(t, cxabi.CxAbiCommandStructErrorCodeNone, CxAbiHostServerCommandStructTypeCodeCxIrRunStartFromCxSource, []byte(text), gid, 1000)
	silent.serverTestAgentCommandRun(t, CxAbiHostServerCommandStructTypeCodeCxIrRunWaitForExitCode, nil, gid)
	const commandCount = 20000
	var commands []byte
	for index := range commandCount {
		commands = append(commands, serverTestCommandStruct(CxAbiHostServerCommandStructTypeCodeCxIrRunReadPrintedBytes, nil, gid, int64(index%1000), 1000)...)
	}
	sent := make(chan error, 1)
	go func() {
		_, err := silent.serverTestAgentTcpSocket.Write(commands)
		sent <- err
	}()
	time.Sleep(50 * time.Millisecond)
	other, _ := serverTestAgentConnect(t, address, keys[1])
	for range 10 {
		otherGid := other.serverTestAgentHostStateCreate(t)
		other.serverTestAgentErrorCheck(t, cxabi.CxAbiCommandStructErrorCodeNone, CxAbiHostServerCommandStructTypeCodeHostStateRemove, nil, otherGid)
	}
	for index := range commandCount {
		output := silent.serverTestAgentOutputRead(t)
		if output.CxAbiCommandStructFieldReadFof(CxAbiHostServerCxIrRunReadPrintedBytesOutputCxIrRunPrintedByteCountReadOffset) != int64(1000-index%1000) {
			t.Fatalf("output %d is % x", index, output[:64])
		}
	}
	if err := <-sent; err != nil {
		t.Error(err)
	}
}

// The end of a connection stops its runs and frees its environments. The end of the
// server stops every run and leaves no environment.
func TestFunctionalServerConnectionEnd(t *testing.T) {
	address, keys, server, end := serverTestStart(t, 1)
	agent, _ := serverTestAgentConnect(t, address, keys[0])
	gid := agent.serverTestAgentHostStateCreate(t)
	agent.serverTestAgentErrorCheck(t, cxabi.CxAbiCommandStructErrorCodeNone, CxAbiHostServerCommandStructTypeCodeCxIrRunStartFromCxSource, []byte("wait"), gid, 4)
	agent.serverTestAgentCommandSend(t, CxAbiHostServerCommandStructTypeCodeCxIrRunWaitForExitCode, nil, gid)
	agent.serverTestAgentTcpSocket.Close() //nolint:errcheck // the server sees the end
	other, _ := serverTestAgentConnect(t, address, keys[1])
	deadline := time.Now().Add(20 * time.Second)
	for {
		output := other.serverTestAgentCommandRun(t, CxAbiHostServerCommandStructTypeCodeHostStateCreate, nil, 1, 1)
		if output.CxAbiCommandStructErrorCodeReadFof() == cxabi.CxAbiCommandStructErrorCodeNone {
			gid = output.CxAbiCommandStructFieldReadFof(CxAbiHostServerHostStateCreateOutputHostStateGidOffset)
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the environment of the ended connection stays")
		}
		time.Sleep(time.Millisecond)
	}
	other.serverTestAgentErrorCheck(t, cxabi.CxAbiCommandStructErrorCodeNone, CxAbiHostServerCommandStructTypeCodeCxIrRunStartFromCxSource, []byte("wait"), gid, 4)
	end()
	if count := server.cxAbiHostServerStateHostStates.CxAbiHostStateReadCount(); count != 0 || server.cxAbiHostServerStateRunningCount != 0 {
		t.Errorf("%d environments and %d runs are left", count, server.cxAbiHostServerStateRunningCount)
	}
}

// The server refuses an address that other computers can reach.
func TestFunctionalServerAddressLoopback(t *testing.T) {
	listener, err := net.Listen("tcp", "0.0.0.0:0") //nolint:gosec // the server refuses it
	if err != nil {
		t.Fatal(err)
	}
	if err := CxAbiHostServerStateMakeFof(CxAbiHostServerOptions{}).CxAbiHostServerStateListenerServeFon(context.Background(), listener); err == nil {
		t.Error("the server listens on every address")
	}
}
