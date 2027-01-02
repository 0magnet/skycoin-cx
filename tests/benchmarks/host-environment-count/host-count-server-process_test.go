package hostenvironmentcount

import (
	"bufio"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	cx "github.com/skycoin/skycoin-cx/t3-cx-terminal-program-cx-command-line"
)

// hostCountServerWithProfileCommand is the first argument of the benchmark that runs the same
// server as cx abi-host-server and writes its profiles to the folder of the second argument.
const hostCountServerWithProfileCommand = "server-with-profile"

// hostCountServerPrintedReadWait is the time between two questions whether a program runs.
const hostCountServerPrintedReadWait = 8 * time.Millisecond

// hostCountServer is one process of cx abi-host-server and its agents.
type hostCountServer struct {
	hostCountServerCommand     *exec.Cmd
	hostCountServerAddress     string
	hostCountServerAgentKeys   [][]byte
	hostCountServerAgents      []*hostCountServerAgent
	hostCountServerOutputLines *bufio.Scanner
	// hostCountServerProfileInput takes the commands of a server with profiles, nil for another.
	hostCountServerProfileInput io.WriteCloser
	// hostCountServerHostStateGids has the environment that each index of a stage uses.
	hostCountServerHostStateGids []int64
}

// hostCountServerStart returns when the server listens.
func hostCountServerStart(options hostCountOptions, agentCount int, environmentCount int) (*hostCountServer, error) {
	arguments := []string{"abi-host-server", "--agents=" + strconv.Itoa(agentCount), "--environments=" + strconv.Itoa(environmentCount)}
	server := &hostCountServer{hostCountServerCommand: exec.Command(options.hostCountOptionsCxPath, arguments...)}
	if options.hostCountOptionsProfile {
		server.hostCountServerCommand = exec.Command(os.Args[0], append([]string{hostCountServerWithProfileCommand, options.hostCountOptionsResultsFolderPath}, arguments...)...)
	}
	server.hostCountServerCommand.Stderr = os.Stderr
	if options.hostCountOptionsProfile {
		input, err := server.hostCountServerCommand.StdinPipe()
		if err != nil {
			return nil, err
		}
		server.hostCountServerProfileInput = input
	}
	output, err := server.hostCountServerCommand.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := server.hostCountServerCommand.Start(); err != nil {
		return nil, err
	}
	lines := bufio.NewScanner(output)
	server.hostCountServerOutputLines = lines
	lines.Scan()
	server.hostCountServerAddress = lines.Text()
	for range agentCount {
		lines.Scan()
		key, err := hex.DecodeString(lines.Text())
		if err != nil {
			return nil, err
		}
		server.hostCountServerAgentKeys = append(server.hostCountServerAgentKeys, key)
	}
	server.hostCountServerAgents = make([]*hostCountServerAgent, agentCount)
	if _, err := server.hostCountServerProfileCommand("cpu-start", "after-start"); err != nil {
		return nil, err
	}
	return server, lines.Err()
}

func (server *hostCountServer) hostCountServerAgentConnectAt(index int) (err error) {
	server.hostCountServerAgents[index], err = hostCountServerAgentConnect(server.hostCountServerAddress, server.hostCountServerAgentKeys[index])
	return err
}

// hostCountServerAgentOf returns the agent of an environment, the only one or its own.
func (server *hostCountServer) hostCountServerAgentOf(index int) *hostCountServerAgent {
	return server.hostCountServerAgents[index%len(server.hostCountServerAgents)]
}

func (server *hostCountServer) hostCountServerStop() error {
	if err := server.hostCountServerCommand.Process.Signal(syscall.SIGTERM); err != nil {
		return err
	}
	return server.hostCountServerCommand.Wait()
}

// hostCountServerKill ends a server after a failed stage.
func (server *hostCountServer) hostCountServerKill() {
	if server.hostCountServerCommand.ProcessState == nil {
		server.hostCountServerCommand.Process.Kill() //nolint:errcheck // an earlier error is the one to report
		server.hostCountServerCommand.Wait()         //nolint:errcheck // a killed process always gives one
	}
}

// hostCountServerWithProfileRun runs cx abi-host-server in this process. Each line on the
// standard input is a command and a name for its files, and its answer is one line.
func hostCountServerWithProfileRun(arguments []string) error {
	runtime.SetMutexProfileFraction(1)
	control := &hostCountServerProfileControl{hostCountServerProfileControlFolderPath: arguments[0]}
	go func() {
		lines := bufio.NewScanner(os.Stdin)
		for lines.Scan() {
			command, name, _ := strings.Cut(lines.Text(), " ")
			answer, err := control.hostCountServerProfileControlExecute(command, name)
			if err != nil {
				answer = err.Error()
			}
			fmt.Println(answer)
		}
	}()
	cx.CommandWithArgumentsExecuteFon(arguments[1:])
	return nil
}

// hostCountServerProgramsLoadedWait returns how many of count endless programs printed their
// first line before the deadline. It asks for the output of all programs at the same time.
func (server *hostCountServer) hostCountServerProgramsLoadedWait(count int, deadline time.Time) (int, error) {
	var loaded atomic.Int64
	var ended sync.WaitGroup
	readErrors := make([]error, count)
	for index := range count {
		ended.Go(func() {
			for time.Now().Before(deadline) {
				printed, err := server.hostCountServerAgentOf(index).hostCountServerAgentPrintedRead(server.hostCountServerHostStateGids[index])
				if err != nil {
					readErrors[index] = err
					return
				}
				if strings.HasPrefix(printed, hostCountLoadedText) {
					loaded.Add(1)
					return
				}
				time.Sleep(hostCountServerPrintedReadWait)
			}
		})
	}
	ended.Wait()
	return int(loaded.Load()), errors.Join(readErrors...)
}
