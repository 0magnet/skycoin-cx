package hostenvironmentcount

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// hostCountProcess is one CX program in its own process, or in its own container.
type hostCountProcess struct {
	hostCountProcessCommand    *exec.Cmd
	hostCountProcessOutput     *os.File
	hostCountProcessFolderPath string
}

// hostCountContainerArguments are the arguments of bwrap. The container has its own
// namespaces, and its root holds only the executable, the program, /proc, /dev and /work.
func hostCountContainerArguments(executablePath string, sourcePath string) []string {
	arguments := []string{"--unshare-user", "--unshare-pid", "--unshare-net", "--unshare-ipc", "--unshare-uts", "--unshare-cgroup", "--hostname", "cx", "--die-with-parent", "--new-session", "--clearenv", "--setenv", "HOME", "/work",
		"--ro-bind", executablePath, "/program"}
	if sourcePath != "" {
		arguments = append(arguments, "--ro-bind", sourcePath, "/program.cx")
	}
	return append(arguments, "--proc", "/proc", "--dev", "/dev", "--tmpfs", "/work", "--chdir", "/work", "/program")
}

// hostCountProcessStart makes the folder of the files and starts the process or the container.
func (measurement *hostCountMeasurement) hostCountProcessStart(point hostCountPoint, index int, program hostCountProgram) (*hostCountProcess, error) {
	process := &hostCountProcess{}
	executablePath, sourcePath := program.hostCountProgramSerializedPath, ""
	if strings.HasSuffix(point.hostCountPointWay, "-with-cx-source") {
		executablePath, sourcePath = measurement.hostCountMeasurementOptions.hostCountOptionsCxPath, program.hostCountProgramSourcePath
	}
	if strings.HasPrefix(point.hostCountPointWay, "container-") {
		process.hostCountProcessCommand = exec.Command("bwrap", hostCountContainerArguments(executablePath, sourcePath)...)
		sourcePath = strings.Repeat("/program.cx", min(1, len(sourcePath)))
	} else {
		process.hostCountProcessFolderPath = filepath.Join(measurement.hostCountMeasurementOptions.hostCountOptionsResultsFolderPath, "environments", fmt.Sprint(index))
		if err := os.MkdirAll(process.hostCountProcessFolderPath, 0o755); err != nil {
			return nil, err
		}
		process.hostCountProcessCommand = exec.Command(executablePath)
		process.hostCountProcessCommand.Dir = process.hostCountProcessFolderPath
	}
	if sourcePath != "" {
		process.hostCountProcessCommand.Args = append(process.hostCountProcessCommand.Args, hostCountLibrariesFlag, sourcePath)
	}
	output, outputWriter, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	defer outputWriter.Close() //nolint:errcheck // the process has its own copy
	process.hostCountProcessCommand.Stdout, process.hostCountProcessCommand.Stderr = outputWriter, outputWriter
	process.hostCountProcessOutput = output
	return process, process.hostCountProcessCommand.Start()
}

// hostCountProcessLoadedWait returns when the program printed its first line.
func (process *hostCountProcess) hostCountProcessLoadedWait() error {
	line := make([]byte, len(hostCountLoadedText))
	if byteCount, err := io.ReadFull(process.hostCountProcessOutput, line); err != nil || string(line) != hostCountLoadedText {
		return fmt.Errorf("a program starts with %q, %w", line[:byteCount], err)
	}
	return nil
}

// hostCountProcessEndWait returns what the program printed after its first line. The end of the
// output is the end of the last process of a container.
func (process *hostCountProcess) hostCountProcessEndWait() (string, error) {
	output, err := io.ReadAll(process.hostCountProcessOutput)
	if err != nil {
		return "", err
	}
	if err := process.hostCountProcessOutput.Close(); err != nil {
		return "", err
	}
	return string(output), process.hostCountProcessCommand.Wait()
}

func (process *hostCountProcess) hostCountProcessFolderRemove() error {
	if process.hostCountProcessFolderPath == "" {
		return nil // The files of a container were in its memory.
	}
	return os.RemoveAll(process.hostCountProcessFolderPath)
}

// hostCountProcessRun runs program to its end and compares what it printed.
func (measurement *hostCountMeasurement) hostCountProcessRun(point hostCountPoint, index int, program hostCountProgram) error {
	process, err := measurement.hostCountProcessStart(point, index, program)
	if err != nil {
		return err
	}
	if err := process.hostCountProcessLoadedWait(); err != nil {
		return err
	}
	printed, err := process.hostCountProcessEndWait()
	if err != nil {
		return fmt.Errorf("%w\n%s", err, printed)
	}
	if hostCountLoadedText+printed != program.hostCountProgramOutputText {
		return fmt.Errorf("a program printed %q, want %q", printed, program.hostCountProgramOutputText)
	}
	return process.hostCountProcessFolderRemove()
}

// hostCountProcessMeasure measures count programs that wait at the same time, each in its own
// process or container, and then count programs that run to their end.
func hostCountProcessMeasure(measurement *hostCountMeasurement, point hostCountPoint) error {
	count, startsAtOnce, programs := point.hostCountPointCount, point.hostCountPointStartsAtOnce, measurement.hostCountMeasurementPrograms
	processes := make([]*hostCountProcess, count)
	createDurations := make([]time.Duration, count)
	err := measurement.hostCountStageMeasure(point, "create-and-load-waiting", count, startsAtOnce, func(index int) (err error) {
		createStart := time.Now()
		if processes[index], err = measurement.hostCountProcessStart(point, index, programs.hostCountProgramsWait); err != nil {
			return err
		}
		createDurations[index] = time.Since(createStart)
		if err := processes[index].hostCountProcessLoadedWait(); err != nil {
			return err
		}
		if index > 0 && index%32 == 0 {
			return measurement.hostCountMemoryCheck(index, count)
		}
		return nil
	})
	if err == nil {
		err = measurement.hostCountMeasurementResults.hostCountResultsStageWrite(point, "create-without-load", hostCountStage{createDurations, 0, 0})
	}
	if err == nil {
		err = measurement.hostCountMemoryWithCgroupMeasure(point, "programs-running")
	}
	if err != nil {
		return errors.Join(err, hostCountProcessesEnd(processes, hostCountSignalKill))
	}
	if err := measurement.hostCountStageMeasure(point, "stop", count, startsAtOnce, func(index int) error {
		if err := processes[index].hostCountProcessCommand.Process.Signal(syscall.SIGTERM); err != nil {
			return err
		}
		if _, err := processes[index].hostCountProcessEndWait(); err != nil && processes[index].hostCountProcessCommand.ProcessState == nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}
	if err := measurement.hostCountStageMeasure(point, "environment-remove", count, startsAtOnce, func(index int) error { return processes[index].hostCountProcessFolderRemove() }); err != nil {
		return err
	}
	if err := measurement.hostCountMemoryMeasure(point, "environments-removed"); err != nil {
		return err
	}
	runCount := count
	if startsAtOnce == 1 {
		runCount = min(count, hostCountSequentialMaximum)
	}
	for _, stage := range []struct {
		name    string
		program hostCountProgram
	}{{"load", programs.hostCountProgramsLoad}, {"load-and-compute", programs.hostCountProgramsCompute}, {"load-and-files", programs.hostCountProgramsFiles}} {
		if err := measurement.hostCountStageMeasure(point, stage.name, runCount, startsAtOnce, func(index int) error {
			return measurement.hostCountProcessRun(point, index, stage.program)
		}); err != nil {
			return err
		}
	}
	time.Sleep(time.Second)
	return measurement.hostCountMemoryWithCgroupMeasure(point, "environments-removed-3-seconds-ago")
}

const (
	hostCountSignalTerminate = syscall.SIGTERM
	hostCountSignalKill      = syscall.SIGKILL
)

// hostCountProcessesEnd sends endSignal to all processes, waits for their ends and removes
// their folders.
func hostCountProcessesEnd(processes []*hostCountProcess, endSignal os.Signal) error {
	var endError error
	for _, process := range processes {
		if process != nil && process.hostCountProcessCommand.Process != nil {
			endError = errors.Join(endError, process.hostCountProcessCommand.Process.Signal(endSignal))
		}
	}
	for _, process := range processes {
		if process == nil || process.hostCountProcessCommand.Process == nil {
			continue
		}
		if _, err := process.hostCountProcessEndWait(); err != nil && process.hostCountProcessCommand.ProcessState == nil {
			endError = errors.Join(endError, err)
		}
		endError = errors.Join(endError, process.hostCountProcessFolderRemove())
	}
	return endError
}
