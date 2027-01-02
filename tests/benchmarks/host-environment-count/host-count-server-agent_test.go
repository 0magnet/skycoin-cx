package hostenvironmentcount

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	cxabihostserver "github.com/skycoin/skycoin-cx/t2-cx-operating-system-access-abi-server-for-several-agents"
)

// hostCountServerCommandWait is the longest time for the output of one command.
const hostCountServerCommandWait = 20 * time.Minute

// hostCountServerAgent is one agent over TCP. Several goroutines send commands at once, and one
// goroutine gives each output to the sender of its command.
type hostCountServerAgent struct {
	hostCountServerAgentTcpSocket net.Conn
	// hostCountServerAgentSendLock keeps the order of the structs and of the senders the same.
	hostCountServerAgentSendLock sync.Mutex
	hostCountServerAgentLock     sync.Mutex
	hostCountServerAgentSenders  []chan cxabi.CxAbiCommandStructBytes
	// hostCountServerAgentExitCodeSenders wait for the end of a run, whose output comes out of order.
	hostCountServerAgentExitCodeSenders map[int64]chan cxabi.CxAbiCommandStructBytes
}

func hostCountServerAgentConnect(address string, key []byte) (*hostCountServerAgent, error) {
	tcpSocket, err := net.Dial("tcp", address)
	if err != nil {
		return nil, err
	}
	agent := &hostCountServerAgent{hostCountServerAgentTcpSocket: tcpSocket, hostCountServerAgentExitCodeSenders: map[int64]chan cxabi.CxAbiCommandStructBytes{}}
	go agent.hostCountServerAgentOutputsRead()
	_, err = agent.hostCountServerAgentCommandExecute(cxabihostserver.CxAbiHostServerCommandStructTypeCodeAgentIdentifyByAgentKey, 0, key, int64(len(key)))
	return agent, err
}

// hostCountServerAgentOutputsRead reads until the connection ends, and then ends each wait.
func (agent *hostCountServerAgent) hostCountServerAgentOutputsRead() {
	for {
		output := make(cxabi.CxAbiCommandStructBytes, cxabi.CxAbiCommandStructHeaderSizeBytes)
		_, err := io.ReadFull(agent.hostCountServerAgentTcpSocket, output)
		if err == nil {
			output = append(output, make([]byte, int(binary.LittleEndian.Uint32(output))-len(output))...)
			_, err = io.ReadFull(agent.hostCountServerAgentTcpSocket, output[cxabi.CxAbiCommandStructHeaderSizeBytes:])
		}
		agent.hostCountServerAgentLock.Lock()
		if err != nil {
			for _, sender := range agent.hostCountServerAgentSenders {
				close(sender)
			}
			for _, sender := range agent.hostCountServerAgentExitCodeSenders {
				close(sender)
			}
			agent.hostCountServerAgentSenders, agent.hostCountServerAgentExitCodeSenders = nil, nil
			agent.hostCountServerAgentLock.Unlock()
			return
		}
		var sender chan cxabi.CxAbiCommandStructBytes
		if output.CxAbiCommandStructTypeCodeReadFof() == cxabihostserver.CxAbiHostServerCommandStructTypeCodeCxIrRunWaitForExitCode {
			hostStateGid := output.CxAbiCommandStructFieldReadFof(cxabihostserver.CxAbiHostServerCxIrRunWaitForExitCodeInputHostStateGidOffset)
			sender = agent.hostCountServerAgentExitCodeSenders[hostStateGid]
			delete(agent.hostCountServerAgentExitCodeSenders, hostStateGid)
		} else {
			sender = agent.hostCountServerAgentSenders[0]
			agent.hostCountServerAgentSenders = agent.hostCountServerAgentSenders[1:]
		}
		agent.hostCountServerAgentLock.Unlock()
		sender <- output
	}
}

var errHostCountServerConnectionEnded = errors.New("the server ended the connection")

// hostCountServerAgentCommandSend sends one struct with inputs, outputCount zero fields and
// content, and returns where its output arrives.
func (agent *hostCountServerAgent) hostCountServerAgentCommandSend(commandType cxabi.CxAbiCommandStructTypeCode, outputCount int, content []byte, inputs ...int64) (chan cxabi.CxAbiCommandStructBytes, error) {
	fields := append(inputs, make([]int64, outputCount)...)
	byteCount := (cxabi.CxAbiCommandStructHeaderSizeBytes + cxabi.CxAbiCommandStructFieldSizeBytes*len(fields) + len(content) + cxabi.CxAbiCommandStructFieldSizeBytes - 1) &^ (cxabi.CxAbiCommandStructFieldSizeBytes - 1)
	command := make(cxabi.CxAbiCommandStructBytes, cxabi.CxAbiCommandStructHeaderSizeBytes, byteCount)
	binary.LittleEndian.PutUint32(command, uint32(byteCount))
	binary.LittleEndian.PutUint16(command[4:], uint16(commandType))
	for _, field := range fields {
		command = binary.LittleEndian.AppendUint64(command, uint64(field))
	}
	command = append(command, content...)[:byteCount]
	sender := make(chan cxabi.CxAbiCommandStructBytes, 1)
	agent.hostCountServerAgentSendLock.Lock()
	defer agent.hostCountServerAgentSendLock.Unlock()
	agent.hostCountServerAgentLock.Lock()
	if agent.hostCountServerAgentExitCodeSenders == nil {
		agent.hostCountServerAgentLock.Unlock()
		return nil, errHostCountServerConnectionEnded
	}
	if commandType == cxabihostserver.CxAbiHostServerCommandStructTypeCodeCxIrRunWaitForExitCode {
		agent.hostCountServerAgentExitCodeSenders[inputs[0]] = sender
	} else {
		agent.hostCountServerAgentSenders = append(agent.hostCountServerAgentSenders, sender)
	}
	agent.hostCountServerAgentLock.Unlock()
	_, err := agent.hostCountServerAgentTcpSocket.Write(command)
	return sender, err
}

// hostCountServerAgentCommandExecute sends one struct and returns its output, or an error for
// an error code.
func (agent *hostCountServerAgent) hostCountServerAgentCommandExecute(commandType cxabi.CxAbiCommandStructTypeCode, outputCount int, content []byte, inputs ...int64) (cxabi.CxAbiCommandStructBytes, error) {
	sender, err := agent.hostCountServerAgentCommandSend(commandType, outputCount, content, inputs...)
	if err != nil {
		return nil, err
	}
	timer := time.NewTimer(hostCountServerCommandWait)
	defer timer.Stop()
	select {
	case output, open := <-sender:
		if !open {
			return nil, errHostCountServerConnectionEnded
		}
		if errorCode := output.CxAbiCommandStructErrorCodeReadFof(); errorCode != cxabi.CxAbiCommandStructErrorCodeNone {
			return nil, fmt.Errorf("command %#x gives error %d", uint16(commandType), errorCode)
		}
		return output, nil
	case <-timer.C:
		return nil, fmt.Errorf("command %#x has no output after %v", uint16(commandType), hostCountServerCommandWait)
	}
}

func (agent *hostCountServerAgent) hostCountServerAgentHostStateCreate(randomSeed int64) (int64, error) {
	output, err := agent.hostCountServerAgentCommandExecute(cxabihostserver.CxAbiHostServerCommandStructTypeCodeHostStateCreate, 1, nil, randomSeed, 0)
	if err != nil {
		return 0, err
	}
	return output.CxAbiCommandStructFieldReadFof(cxabihostserver.CxAbiHostServerHostStateCreateOutputHostStateGidOffset), nil
}

func (agent *hostCountServerAgent) hostCountServerAgentHostStateRemove(hostStateGid int64) error {
	_, err := agent.hostCountServerAgentCommandExecute(cxabihostserver.CxAbiHostServerCommandStructTypeCodeHostStateRemove, 0, nil, hostStateGid)
	return err
}

func (agent *hostCountServerAgent) hostCountServerAgentRunStart(hostStateGid int64, program hostCountProgram) error {
	source := program.hostCountProgramSourceText
	_, err := agent.hostCountServerAgentCommandExecute(cxabihostserver.CxAbiHostServerCommandStructTypeCodeCxIrRunStartFromCxSource, 0, []byte(source), hostStateGid, int64(len(source)))
	return err
}

func (agent *hostCountServerAgent) hostCountServerAgentRunEndWait(hostStateGid int64) (int64, error) {
	output, err := agent.hostCountServerAgentCommandExecute(cxabihostserver.CxAbiHostServerCommandStructTypeCodeCxIrRunWaitForExitCode, 1, nil, hostStateGid)
	if err != nil {
		return 0, err
	}
	return output.CxAbiCommandStructFieldReadFof(cxabihostserver.CxAbiHostServerCxIrRunWaitForExitCodeOutputCxIrRunExitCodeOffset), nil
}

// hostCountServerAgentRun starts program and waits until it ended with exit code 0.
func (agent *hostCountServerAgent) hostCountServerAgentRun(hostStateGid int64, program hostCountProgram) error {
	if err := agent.hostCountServerAgentRunStart(hostStateGid, program); err != nil {
		return err
	}
	exitCode, err := agent.hostCountServerAgentRunEndWait(hostStateGid)
	if err == nil && exitCode != 0 {
		printed, _ := agent.hostCountServerAgentPrintedRead(hostStateGid) //nolint:errcheck // the text is only for the error
		return fmt.Errorf("exit code %d\n%s", exitCode, printed)
	}
	return err
}

func (agent *hostCountServerAgent) hostCountServerAgentPrintedRead(hostStateGid int64) (string, error) {
	output, err := agent.hostCountServerAgentCommandExecute(cxabihostserver.CxAbiHostServerCommandStructTypeCodeCxIrRunReadPrintedBytes, 1, nil, hostStateGid, 0, 1024)
	if err != nil {
		return "", err
	}
	byteCount := output.CxAbiCommandStructFieldReadFof(cxabihostserver.CxAbiHostServerCxIrRunReadPrintedBytesOutputCxIrRunPrintedByteCountReadOffset)
	return string(output[cxabihostserver.CxAbiHostServerCxIrRunReadPrintedBytesOutputCxIrRunPrintedBytesReadOffset:][:byteCount]), nil
}

func (agent *hostCountServerAgent) hostCountServerAgentRunStop(hostStateGid int64) error {
	_, err := agent.hostCountServerAgentCommandExecute(cxabihostserver.CxAbiHostServerCommandStructTypeCodeCxIrRunStop, 0, nil, hostStateGid)
	return err
}
