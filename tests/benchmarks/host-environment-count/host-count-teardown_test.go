package hostenvironmentcount

import (
	"bytes"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	cxabihostserver "github.com/skycoin/skycoin-cx/t2-cx-operating-system-access-abi-server-for-several-agents"
)

const (
	hostCountTeardownFileName = "teardown.tsv"
	// hostCountTeardownRounds is how often the environments are made and removed for one ending.
	hostCountTeardownRounds = 32
	// hostCountTeardownWait is how long the parts of a removed environment may take to go.
	hostCountTeardownWait = 10 * time.Second
	// hostCountTeardownFilesWait is when most of 64 processes write files and some have ended.
	hostCountTeardownFilesWait = 256 * time.Millisecond
)

// hostCountTeardownColumns names the numbers of hostCountTeardownCounts.
const hostCountTeardownColumns = "processes\tzombies\tthreads\topen_files\tsockets\tnamespaces\tmounts\tcontrol_groups\tfiles_of_environments\tfiles_in_temporary_folder"

// hostCountTeardownCounts counts what is there of all processes of the control group but the
// benchmark, and of the places where a program could leave something.
type hostCountTeardownCounts struct {
	hostCountTeardownCountsProcesses        int
	hostCountTeardownCountsZombies          int
	hostCountTeardownCountsThreads          int
	hostCountTeardownCountsOpenFiles        int
	hostCountTeardownCountsSockets          int
	hostCountTeardownCountsNamespaces       int
	hostCountTeardownCountsMounts           int
	hostCountTeardownCountsControlGroups    int
	hostCountTeardownCountsEnvironmentFiles int
	hostCountTeardownCountsTemporaryFolder  int
}

func (counts hostCountTeardownCounts) hostCountTeardownCountsText() string {
	return fmt.Sprintf("%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d", counts.hostCountTeardownCountsProcesses, counts.hostCountTeardownCountsZombies, counts.hostCountTeardownCountsThreads, counts.hostCountTeardownCountsOpenFiles, counts.hostCountTeardownCountsSockets,
		counts.hostCountTeardownCountsNamespaces, counts.hostCountTeardownCountsMounts, counts.hostCountTeardownCountsControlGroups, counts.hostCountTeardownCountsEnvironmentFiles, counts.hostCountTeardownCountsTemporaryFolder)
}

// hostCountTeardownCountsRead looks at every process of the control group, so it also finds one
// whose parent is gone.
func (measurement *hostCountMeasurement) hostCountTeardownCountsRead() (hostCountTeardownCounts, error) {
	var counts hostCountTeardownCounts
	groupPath := measurement.hostCountMeasurementCgroup.hostCountCgroupFolderPath
	content, err := os.ReadFile(filepath.Join(groupPath, "cgroup.threads"))
	if err != nil {
		return counts, err
	}
	processes := map[string]bool{}
	for _, thread := range strings.Fields(string(content)) {
		status, err := os.ReadFile(filepath.Join("/proc", thread, "status"))
		if err != nil {
			continue // The thread ended.
		}
		processIdentifier := strconv.FormatInt(hostCountStatusNumberRead(status, "Tgid:"), 10)
		if processIdentifier != strconv.Itoa(os.Getpid()) && processIdentifier != strconv.Itoa(os.Getppid()) {
			counts.hostCountTeardownCountsThreads++
			processes[processIdentifier] = true
		}
	}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return counts, err
	}
	for _, entry := range entries {
		status, err := os.ReadFile(filepath.Join("/proc", entry.Name(), "status"))
		if err == nil && hostCountStatusNumberRead(status, "PPid:") == int64(os.Getpid()) && bytes.Contains(status, []byte("State:\tZ")) {
			counts.hostCountTeardownCountsZombies++
		}
	}
	counts.hostCountTeardownCountsProcesses = len(processes)
	namespaces := map[string]bool{}
	for processIdentifier := range processes {
		openFiles, _ := filepath.Glob(filepath.Join("/proc", processIdentifier, "fd", "*")) //nolint:errcheck // the pattern is fixed
		counts.hostCountTeardownCountsOpenFiles += len(openFiles)
		for _, openFile := range openFiles {
			if target, err := os.Readlink(openFile); err == nil && strings.HasPrefix(target, "socket:") {
				counts.hostCountTeardownCountsSockets++
			}
		}
		links, _ := filepath.Glob(filepath.Join("/proc", processIdentifier, "ns", "*")) //nolint:errcheck // the pattern is fixed
		for _, link := range links {
			target, err := os.Readlink(link)
			own, ownError := os.Readlink(filepath.Join("/proc/self/ns", filepath.Base(link)))
			if err == nil && ownError == nil && target != own {
				namespaces[target] = true
			}
		}
	}
	counts.hostCountTeardownCountsNamespaces = len(namespaces)
	mounts, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return counts, err
	}
	counts.hostCountTeardownCountsMounts = bytes.Count(mounts, []byte("\n"))
	groups, err := filepath.Glob(filepath.Join(groupPath, "*", "cgroup.procs"))
	if err != nil {
		return counts, err
	}
	counts.hostCountTeardownCountsControlGroups = len(groups)
	environmentFiles, err := filepath.Glob(filepath.Join(measurement.hostCountMeasurementOptions.hostCountOptionsResultsFolderPath, "environments", "*", "*"))
	if err != nil {
		return counts, err
	}
	counts.hostCountTeardownCountsEnvironmentFiles = len(environmentFiles)
	temporary, err := os.ReadDir(os.TempDir())
	counts.hostCountTeardownCountsTemporaryFolder = len(temporary)
	return counts, err
}

// hostCountTeardownWrite writes the counts after one ending, and the numbers of the server.
func (measurement *hostCountMeasurement) hostCountTeardownWrite(point hostCountPoint, moment string, serverNumbers string) error {
	counts, err := measurement.hostCountTeardownCountsRead()
	if err != nil {
		return err
	}
	if serverNumbers == "" {
		serverNumbers = strings.Repeat("\t", strings.Count(hostCountServerRuntimeColumns, "\t"))
	}
	return measurement.hostCountMeasurementResults.hostCountResultsLineWrite(hostCountTeardownFileName, hostCountTeardownColumns+"\t"+hostCountServerRuntimeColumns, point, moment, counts.hostCountTeardownCountsText()+"\t"+serverNumbers)
}

// hostCountServerNumbersSettled waits until the server has at most goroutineCount goroutines or
// the longest time is over, collects and returns the numbers.
func (server *hostCountServer) hostCountServerNumbersSettled(goroutineCount int) (string, error) {
	for deadline := time.Now().Add(hostCountTeardownWait); ; time.Sleep(hostCountServerPrintedReadWait) {
		numbers, err := server.hostCountServerProfileCommand("numbers", "")
		if err != nil {
			return "", err
		}
		goroutinesText, _, _ := strings.Cut(numbers, "\t")
		if count, err := strconv.Atoi(goroutinesText); err != nil || count <= goroutineCount || time.Now().After(deadline) {
			break
		}
	}
	return server.hostCountServerProfileCommand("collect", "")
}

// hostCountServerTeardownMeasure makes environments with programs and ends them in three ways,
// many rounds each in one server, and then interrupts servers.
func hostCountServerTeardownMeasure(measurement *hostCountMeasurement, point hostCountPoint) error {
	server, err := hostCountServerStart(measurement.hostCountMeasurementOptions, 1, point.hostCountPointCount)
	if err != nil {
		return err
	}
	if err := server.hostCountServerAgentConnectAt(0); err != nil {
		return err
	}
	if _, err := server.hostCountServerProfileCommand("cpu-stop", ""); err != nil {
		return err
	}
	numbers, err := server.hostCountServerNumbersSettled(0)
	if err != nil {
		return err
	}
	goroutinesText, _, _ := strings.Cut(numbers, "\t")
	goroutineCount, err := strconv.Atoi(goroutinesText)
	if err != nil {
		return err
	}
	for _, profileName := range []string{"goroutine", "heap"} {
		if _, err := server.hostCountServerProfileCommand(profileName, "teardown-before"); err != nil {
			return err
		}
	}
	if err := measurement.hostCountTeardownWrite(point, "server-started", numbers); err != nil {
		return err
	}
	server.hostCountServerHostStateGids = make([]int64, point.hostCountPointCount)
	for _, ending := range []string{"remove-after-end", "remove-while-running", "connection-broken-while-running"} {
		for round := 1; round <= hostCountTeardownRounds; round++ {
			if err := measurement.hostCountServerTeardownRound(point, server, ending); err != nil {
				server.hostCountServerKill()
				return fmt.Errorf("%s, round %d: %w", ending, round, err)
			}
			numbers, err := server.hostCountServerNumbersSettled(goroutineCount)
			if err != nil {
				return err
			}
			if err := measurement.hostCountTeardownWrite(point, fmt.Sprintf("%s-round-%02d", ending, round), numbers); err != nil {
				return err
			}
		}
	}
	for _, profileName := range []string{"goroutine", "heap"} {
		if _, err := server.hostCountServerProfileCommand(profileName, "teardown-after"); err != nil {
			return err
		}
	}
	if err := server.hostCountServerStop(); err != nil {
		return err
	}
	return measurement.hostCountServerInterruptMeasure(point)
}

// hostCountServerTeardownRound makes the environments, ends them as ending says and checks
// that the old gids name nothing and that a new environment has the next generation.
func (measurement *hostCountMeasurement) hostCountServerTeardownRound(point hostCountPoint, server *hostCountServer, ending string) error {
	gids, programs := server.hostCountServerHostStateGids, measurement.hostCountMeasurementPrograms
	for index := range gids {
		var err error
		previous := cxabi.CxAbiHostStateGid(gids[index])
		if gids[index], err = server.hostCountServerAgents[0].hostCountServerAgentHostStateCreate(int64(index)); err != nil {
			return err
		}
		created := cxabi.CxAbiHostStateGid(gids[index])
		if previous != cxabi.CxAbiHostStateGidNil && (cxabi.CxAbiHostStateGidReadIndex(created) != cxabi.CxAbiHostStateGidReadIndex(previous) || cxabi.CxAbiHostStateGidReadGeneration(created) != cxabi.CxAbiHostStateGidReadGeneration(previous)+1) {
			return fmt.Errorf("environment %#x follows %#x", int64(created), int64(previous))
		}
	}
	if ending == "remove-after-end" {
		for _, program := range []hostCountProgram{programs.hostCountProgramsLoad, programs.hostCountProgramsFiles} {
			if err := measurement.hostCountStageMeasure(point, ending, len(gids), 8, func(index int) error {
				return server.hostCountServerAgents[0].hostCountServerAgentRun(gids[index], program)
			}); err != nil {
				return err
			}
		}
	} else if err := measurement.hostCountServerEndlessStart(point, server); err != nil {
		return err
	}
	if ending == "connection-broken-while-running" {
		if err := server.hostCountServerAgents[0].hostCountServerAgentTcpSocket.Close(); err != nil {
			return err
		}
		for deadline := time.Now().Add(hostCountTeardownWait); ; time.Sleep(hostCountServerPrintedReadWait) {
			// The agent gets error 25 until the server removed its old connection.
			if err := server.hostCountServerAgentConnectAt(0); err == nil {
				break
			} else if time.Now().After(deadline) {
				return err
			}
		}
	} else if err := measurement.hostCountStageMeasure(point, "remove-"+ending, len(gids), 8, func(index int) error {
		return server.hostCountServerAgents[0].hostCountServerAgentHostStateRemove(gids[index])
	}); err != nil {
		return err
	}
	for _, gid := range gids {
		for _, commandType := range []cxabi.CxAbiCommandStructTypeCode{cxabihostserver.CxAbiHostServerCommandStructTypeCodeHostStateRemove, cxabihostserver.CxAbiHostServerCommandStructTypeCodeCxIrRunStop} {
			sender, err := server.hostCountServerAgents[0].hostCountServerAgentCommandSend(commandType, 0, nil, gid)
			if err != nil {
				return err
			}
			if output := <-sender; output.CxAbiCommandStructErrorCodeReadFof() != cxabi.CxAbiCommandStructErrorCodeHostStateGidInvalid {
				return fmt.Errorf("command %#x gives error %d for a removed environment", uint16(commandType), output.CxAbiCommandStructErrorCodeReadFof())
			}
		}
	}
	// The slots are free when the runs have ended, so the next round finds the same indexes.
	_, err := server.hostCountServerNumbersSettled(8)
	return err
}

// hostCountServerInterruptMeasure interrupts servers without programs, with programs that run
// and with programs that wait for their compile.
func (measurement *hostCountMeasurement) hostCountServerInterruptMeasure(point hostCountPoint) error {
	for _, ending := range []string{"interrupt-without-programs", "interrupt-while-running", "interrupt-while-loading"} {
		for round := 1; round <= 8; round++ {
			server, err := measurement.hostCountServerOpen(point, 1)
			if err != nil {
				return err
			}
			switch ending {
			case "interrupt-while-running":
				err = measurement.hostCountServerEndlessStart(point, server)
			case "interrupt-while-loading":
				for _, gid := range server.hostCountServerHostStateGids {
					err = errors.Join(err, server.hostCountServerAgents[0].hostCountServerAgentRunStart(gid, measurement.hostCountMeasurementPrograms.hostCountProgramsLoad))
				}
			}
			if err != nil {
				server.hostCountServerKill()
				return err
			}
			if err := measurement.hostCountStageMeasure(point, ending, 1, 1, func(int) error {
				if err := server.hostCountServerCommand.Process.Signal(os.Interrupt); err != nil {
					return err
				}
				return server.hostCountServerCommand.Wait()
			}); err != nil {
				return err
			}
			if tcpSocket, err := net.Dial("tcp", server.hostCountServerAddress); !errors.Is(err, syscall.ECONNREFUSED) {
				return errors.Join(fmt.Errorf("the port of an ended server is open: %w", err), tcpSocket.Close())
			}
			if err := measurement.hostCountTeardownWrite(point, fmt.Sprintf("%s-round-%02d", ending, round), ""); err != nil {
				return err
			}
		}
	}
	return nil
}

// hostCountProcessTeardownMeasure ends processes or containers in four ways, many rounds each.
func hostCountProcessTeardownMeasure(measurement *hostCountMeasurement, point hostCountPoint) error {
	if err := measurement.hostCountTeardownWrite(point, "before-start", ""); err != nil {
		return err
	}
	programs := measurement.hostCountMeasurementPrograms
	for _, ending := range []string{"end-of-program", "sigterm-while-running", "sigkill-while-running", "sigkill-while-files-are-written"} {
		for round := 1; round <= hostCountTeardownRounds; round++ {
			processes := make([]*hostCountProcess, point.hostCountPointCount)
			if err := measurement.hostCountStageMeasure(point, ending, len(processes), 8, func(index int) (err error) {
				switch ending {
				case "end-of-program":
					return measurement.hostCountProcessRun(point, index, programs.hostCountProgramsFiles)
				case "sigkill-while-files-are-written":
					processes[index], err = measurement.hostCountProcessStart(point, index, programs.hostCountProgramsFiles)
					return err
				}
				if processes[index], err = measurement.hostCountProcessStart(point, index, programs.hostCountProgramsWait); err != nil {
					return err
				}
				return processes[index].hostCountProcessLoadedWait()
			}); err != nil {
				return errors.Join(err, hostCountProcessesEnd(processes, hostCountSignalKill))
			}
			if ending == "sigkill-while-files-are-written" {
				time.Sleep(hostCountTeardownFilesWait)
				for _, process := range processes {
					if err := process.hostCountProcessCommand.Process.Kill(); err != nil {
						return err
					}
				}
				for _, process := range processes {
					// A killed process gives an error here, and its output ends with it.
					process.hostCountProcessEndWait() //nolint:errcheck // a killed process always gives one
				}
				if err := measurement.hostCountTeardownWrite(point, fmt.Sprintf("%s-before-removal-round-%02d", ending, round), ""); err != nil {
					return err
				}
				for _, process := range processes {
					if err := process.hostCountProcessFolderRemove(); err != nil {
						return err
					}
				}
			} else if ending != "end-of-program" {
				endSignal := hostCountSignalKill
				if ending == "sigterm-while-running" {
					endSignal = hostCountSignalTerminate
				}
				if err := hostCountProcessesEnd(processes, endSignal); err != nil {
					return err
				}
			}
			if err := measurement.hostCountTeardownWrite(point, fmt.Sprintf("%s-round-%02d", ending, round), ""); err != nil {
				return err
			}
		}
	}
	return nil
}
