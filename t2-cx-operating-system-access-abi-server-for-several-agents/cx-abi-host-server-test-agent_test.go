package cxabihostserver

import (
	"encoding/binary"
	"net"
	"testing"
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
)

// serverTestAgent is one agent of a test, connected over TCP.
type serverTestAgent struct {
	serverTestAgentTcpSocket net.Conn
}

func serverTestAgentConnect(t *testing.T, address net.Addr, key CxAbiHostServerAgentKey) (*serverTestAgent, cxabi.CxAbiCommandStructErrorCode) {
	t.Helper()
	tcpSocket, err := net.Dial("tcp", address.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { tcpSocket.Close() }) //nolint:errcheck // the test is over
	if err := tcpSocket.SetDeadline(time.Now().Add(30 * time.Second)); err != nil {
		t.Fatal(err)
	}
	agent := &serverTestAgent{tcpSocket}
	output := agent.serverTestAgentCommandRun(t, CxAbiHostServerCommandStructTypeCodeAgentIdentifyByAgentKey, key[:], int64(len(key)))
	return agent, output.CxAbiCommandStructErrorCodeReadFof()
}

// serverTestCommandStruct returns a struct with the inputs, zero outputs and then content.
func serverTestCommandStruct(commandType cxabi.CxAbiCommandStructTypeCode, content []byte, inputs ...int64) cxabi.CxAbiCommandStructBytes {
	fixedSizeBytes := cxabi.CxAbiCommandStructHeaderSizeBytes + cxabi.CxAbiCommandStructFieldSizeBytes*len(inputs)
	if definition, found := cxAbiHostServerCommandStructDefinitionFindFof(commandType); found {
		fixedSizeBytes = cxAbiHostServerCommandStructFixedSizeBytesReadFof(definition)
	}
	command := make(cxabi.CxAbiCommandStructBytes, (fixedSizeBytes+len(content)+7)/8*8)
	binary.LittleEndian.PutUint32(command, uint32(len(command)))
	binary.LittleEndian.PutUint16(command[cxabi.CxAbiCommandStructHeaderTypeCodeOffset:], uint16(commandType))
	for index, input := range inputs {
		command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructHeaderSizeBytes+cxabi.CxAbiCommandStructFieldSizeBytes*index, input)
	}
	copy(command[fixedSizeBytes:], content)
	return command
}

func (agent *serverTestAgent) serverTestAgentCommandSend(t *testing.T, commandType cxabi.CxAbiCommandStructTypeCode, content []byte, inputs ...int64) {
	t.Helper()
	if _, err := agent.serverTestAgentTcpSocket.Write(serverTestCommandStruct(commandType, content, inputs...)); err != nil {
		t.Fatal(err)
	}
}

func (agent *serverTestAgent) serverTestAgentOutputRead(t *testing.T) cxabi.CxAbiCommandStructBytes {
	t.Helper()
	output, err := cxAbiHostConnectionCommandStructRead(agent.serverTestAgentTcpSocket, 1<<21)
	if err != nil {
		t.Fatal(err)
	}
	return output
}

func (agent *serverTestAgent) serverTestAgentCommandRun(t *testing.T, commandType cxabi.CxAbiCommandStructTypeCode, content []byte, inputs ...int64) cxabi.CxAbiCommandStructBytes {
	t.Helper()
	agent.serverTestAgentCommandSend(t, commandType, content, inputs...)
	return agent.serverTestAgentOutputRead(t)
}

func (agent *serverTestAgent) serverTestAgentErrorCheck(t *testing.T, want cxabi.CxAbiCommandStructErrorCode, commandType cxabi.CxAbiCommandStructTypeCode, content []byte, inputs ...int64) {
	t.Helper()
	if got := agent.serverTestAgentCommandRun(t, commandType, content, inputs...).CxAbiCommandStructErrorCodeReadFof(); got != want {
		t.Errorf("command %#x with inputs %v: error %d, want %d", uint16(commandType), inputs, got, want)
	}
}

func (agent *serverTestAgent) serverTestAgentHostStateCreate(t *testing.T) int64 {
	t.Helper()
	output := agent.serverTestAgentCommandRun(t, CxAbiHostServerCommandStructTypeCodeHostStateCreate, nil, 7, 0)
	if commandError := output.CxAbiCommandStructErrorCodeReadFof(); commandError != cxabi.CxAbiCommandStructErrorCodeNone {
		t.Fatalf("host-state_create gives error %d", commandError)
	}
	return output.CxAbiCommandStructFieldReadFof(CxAbiHostServerHostStateCreateOutputHostStateGidOffset)
}
