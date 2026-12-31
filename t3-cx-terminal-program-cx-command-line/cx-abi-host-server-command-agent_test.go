package cx

import (
	"encoding/binary"
	"io"
	"net"
	"testing"
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	cxabihostserver "github.com/skycoin/skycoin-cx/t2-cx-operating-system-access-abi-server-for-several-agents"
)

// serverCommandTestAgent is an agent that writes and reads the structs as bytes, as an
// agent in any other language does.
type serverCommandTestAgent struct {
	serverCommandTestAgentTcpSocket net.Conn
}

func serverCommandTestAgentConnect(t testing.TB, address string, key []byte) *serverCommandTestAgent {
	t.Helper()
	tcpSocket, err := net.Dial("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { tcpSocket.Close() }) //nolint:errcheck // the test is over
	if err := tcpSocket.SetDeadline(time.Now().Add(2 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	agent := &serverCommandTestAgent{tcpSocket}
	agent.serverCommandTestAgentOutputWant(t, 0, cxabihostserver.CxAbiHostServerCommandStructTypeCodeAgentIdentifyByAgentKey, 0, key, int64(len(key)))
	return agent
}

// serverCommandTestAgentCommandRun sends one struct with inputs, outputCount zero fields and content,
// and reads one output.
func (agent *serverCommandTestAgent) serverCommandTestAgentCommandRun(t testing.TB, commandType cxabi.CxAbiCommandStructTypeCode, outputCount int, content []byte, inputs ...int64) cxabi.CxAbiCommandStructBytes {
	t.Helper()
	fields := append(inputs, make([]int64, outputCount)...)
	command := binary.LittleEndian.AppendUint32(nil, uint32((16+8*len(fields)+len(content)+7)/8*8))
	command = binary.LittleEndian.AppendUint16(command, uint16(commandType))
	command = append(command, make([]byte, 10)...)
	for _, field := range fields {
		command = binary.LittleEndian.AppendUint64(command, uint64(field))
	}
	command = append(command, content...)
	command = append(command, make([]byte, (8-len(command)%8)%8)...)
	if _, err := agent.serverCommandTestAgentTcpSocket.Write(command); err != nil {
		t.Fatal(err)
	}
	output := make(cxabi.CxAbiCommandStructBytes, 16)
	if _, err := io.ReadFull(agent.serverCommandTestAgentTcpSocket, output); err != nil {
		t.Fatal(err)
	}
	output = append(output, make([]byte, binary.LittleEndian.Uint32(output)-16)...)
	if _, err := io.ReadFull(agent.serverCommandTestAgentTcpSocket, output[16:]); err != nil {
		t.Fatal(err)
	}
	return output
}

func (agent *serverCommandTestAgent) serverCommandTestAgentOutputWant(t testing.TB, want cxabi.CxAbiCommandStructErrorCode, commandType cxabi.CxAbiCommandStructTypeCode, outputCount int, content []byte, inputs ...int64) cxabi.CxAbiCommandStructBytes {
	t.Helper()
	output := agent.serverCommandTestAgentCommandRun(t, commandType, outputCount, content, inputs...)
	if got := output.CxAbiCommandStructErrorCodeReadFof(); got != want {
		t.Errorf("command %#x with %v gives error %d, want %d", uint16(commandType), inputs, got, want)
	}
	return output
}

func (agent *serverCommandTestAgent) serverCommandTestAgentHostStateCreate(t testing.TB, randomSeed int64) int64 {
	t.Helper()
	return agent.serverCommandTestAgentOutputWant(t, 0, cxabihostserver.CxAbiHostServerCommandStructTypeCodeHostStateCreate, 1, nil, randomSeed, 1700000000000000000).
		CxAbiCommandStructFieldReadFof(cxabihostserver.CxAbiHostServerHostStateCreateOutputHostStateGidOffset)
}

func (agent *serverCommandTestAgent) serverCommandTestAgentRunStart(t testing.TB, hostStateGid int64, source string) {
	t.Helper()
	agent.serverCommandTestAgentOutputWant(t, 0, cxabihostserver.CxAbiHostServerCommandStructTypeCodeCxIrRunStartFromCxSource, 0, []byte(source), hostStateGid, int64(len(source)))
}

// serverCommandTestAgentRunEnd waits for the end of the run and returns its exit code and
// what it printed.
func (agent *serverCommandTestAgent) serverCommandTestAgentRunEnd(t testing.TB, hostStateGid int64) (int64, string) {
	t.Helper()
	exitCode := agent.serverCommandTestAgentOutputWant(t, 0, cxabihostserver.CxAbiHostServerCommandStructTypeCodeCxIrRunWaitForExitCode, 1, nil, hostStateGid).
		CxAbiCommandStructFieldReadFof(cxabihostserver.CxAbiHostServerCxIrRunWaitForExitCodeOutputCxIrRunExitCodeOffset)
	output := agent.serverCommandTestAgentOutputWant(t, 0, cxabihostserver.CxAbiHostServerCommandStructTypeCodeCxIrRunReadPrintedBytes, 1, nil, hostStateGid, 0, 1<<16)
	byteCount := output.CxAbiCommandStructFieldReadFof(cxabihostserver.CxAbiHostServerCxIrRunReadPrintedBytesOutputCxIrRunPrintedByteCountReadOffset)
	return exitCode, string(output[cxabihostserver.CxAbiHostServerCxIrRunReadPrintedBytesOutputCxIrRunPrintedBytesReadOffset:][:byteCount])
}

func (agent *serverCommandTestAgent) serverCommandTestAgentRunWant(t testing.TB, hostStateGid int64, source string) string {
	t.Helper()
	agent.serverCommandTestAgentRunStart(t, hostStateGid, source)
	exitCode, printed := agent.serverCommandTestAgentRunEnd(t, hostStateGid)
	if exitCode != valuetypes.CXSuccess {
		t.Fatalf("exit %d\n%s", exitCode, printed)
	}
	return printed
}
