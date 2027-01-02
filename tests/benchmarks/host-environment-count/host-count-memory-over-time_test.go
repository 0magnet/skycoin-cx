package hostenvironmentcount

import (
	"fmt"
	"os"
	"strings"
	"time"
)

const (
	hostCountRuntimeFileName = "runtime.tsv"
	hostCountSystemFileName  = "system-memory.tsv"
)

// hostCountSystemMemoryNames are the lines of /proc/meminfo that tell what the whole computer
// uses, the kernel included.
var hostCountSystemMemoryNames = []string{"MemFree", "MemAvailable", "AnonPages", "AnonHugePages", "Cached", "SReclaimable", "SUnreclaim", "KernelStack", "PageTables", "Percpu"}

// hostCountMomentWrite writes the memory of the processes, of the Go runtime of the server and
// of the whole computer.
func (measurement *hostCountMeasurement) hostCountMomentWrite(point hostCountPoint, moment string, server *hostCountServer) error {
	if err := measurement.hostCountMemoryMeasure(point, moment); err != nil {
		return err
	}
	if server != nil {
		numbers, err := server.hostCountServerProfileCommand("numbers", moment)
		if err != nil {
			return err
		}
		if err := measurement.hostCountMeasurementResults.hostCountResultsLineWrite(hostCountRuntimeFileName, hostCountServerRuntimeColumns, point, moment, numbers); err != nil {
			return err
		}
	}
	content, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return err
	}
	var numbers []string
	for _, name := range hostCountSystemMemoryNames {
		numbers = append(numbers, fmt.Sprint(hostCountStatusNumberRead(content, name+":")))
	}
	return measurement.hostCountMeasurementResults.hostCountResultsLineWrite(hostCountSystemFileName, strings.Join(hostCountSystemMemoryNames, "_kibibytes\t")+"_kibibytes", point, moment, strings.Join(numbers, "\t"))
}

// hostCountMomentsAfterRemoval writes the memory right after a removal and at each of seconds
// after it.
func (measurement *hostCountMeasurement) hostCountMomentsAfterRemoval(point hostCountPoint, round string, server *hostCountServer, seconds []int) error {
	removed := time.Now()
	for _, second := range append([]int{0}, seconds...) {
		time.Sleep(time.Until(removed.Add(time.Duration(second) * time.Second)))
		if err := measurement.hostCountMomentWrite(point, fmt.Sprintf("%sremoved-%03d-seconds-ago", round, second), server); err != nil {
			return err
		}
	}
	return nil
}

var hostCountSecondsAfterRemoval = []int{10, 60, 120, 300}

// hostCountServerMemoryRound makes the environments, runs programs in them and removes them.
func (measurement *hostCountMeasurement) hostCountServerMemoryRound(point hostCountPoint, round string, server *hostCountServer, programNames string, seconds []int) error {
	agent, count, programs := server.hostCountServerAgents[0], point.hostCountPointCount, measurement.hostCountMeasurementPrograms
	each := func(stageName string, step func(index int) error) error {
		if err := measurement.hostCountStageMeasure(point, round+stageName, count, 8, step); err != nil {
			return err
		}
		return measurement.hostCountMomentWrite(point, round+"after-"+stageName, server)
	}
	if err := each("create", func(index int) (err error) {
		server.hostCountServerHostStateGids[index], err = agent.hostCountServerAgentHostStateCreate(int64(index))
		return err
	}); err != nil {
		return err
	}
	for _, stage := range []struct {
		name    string
		program hostCountProgram
	}{{"load", programs.hostCountProgramsLoad}, {"wait", programs.hostCountProgramsWait}, {"compute", programs.hostCountProgramsCompute}, {"files", programs.hostCountProgramsFiles}} {
		if !strings.Contains(programNames, stage.name) {
			continue
		}
		if stage.name == "wait" {
			if count >= measurement.hostCountMeasurementEndlessCountLimit {
				continue
			}
			if err := measurement.hostCountServerEndlessStart(point, server); err != nil {
				return err
			}
			if err := measurement.hostCountMomentWrite(point, round+"while-programs-run", server); err != nil {
				return err
			}
			if err := measurement.hostCountServerEndlessStop(point, server); err != nil {
				return err
			}
			if err := measurement.hostCountMomentWrite(point, round+"after-stop", server); err != nil {
				return err
			}
			continue
		}
		if err := each(stage.name, func(index int) error {
			return agent.hostCountServerAgentRun(server.hostCountServerHostStateGids[index], stage.program)
		}); err != nil {
			return err
		}
	}
	if err := measurement.hostCountStageMeasure(point, round+"remove", count, 8, func(index int) error {
		return agent.hostCountServerAgentHostStateRemove(server.hostCountServerHostStateGids[index])
	}); err != nil {
		return err
	}
	return measurement.hostCountMomentsAfterRemoval(point, round, server, seconds)
}

// hostCountServerMemoryMeasure follows the memory of a server over two rounds. The name of the
// way says which programs run. At the end two collections show what is still reachable.
func hostCountServerMemoryMeasure(measurement *hostCountMeasurement, point hostCountPoint) error {
	programNames, rounds, seconds := "load wait compute files", []string{"round-1-", "round-2-"}, hostCountSecondsAfterRemoval
	if _, only, found := strings.Cut(point.hostCountPointWay, "-only-"); found {
		programNames, rounds, seconds = only, rounds[:1], []int{10}
	} else if point.hostCountPointCount != 512 {
		rounds = rounds[:1]
	}
	if err := measurement.hostCountMomentWrite(point, "before-start", nil); err != nil {
		return err
	}
	server, err := hostCountServerStart(measurement.hostCountMeasurementOptions, 1, point.hostCountPointCount+hostCountCreatesWhileRunning)
	if err != nil {
		return err
	}
	server.hostCountServerHostStateGids = make([]int64, point.hostCountPointCount)
	steps := []func() error{
		func() error { return server.hostCountServerAgentConnectAt(0) },
		func() error { _, err := server.hostCountServerProfileCommand("cpu-stop", ""); return err },
		func() error { return measurement.hostCountMomentWrite(point, "server-started", server) },
	}
	for _, round := range rounds {
		steps = append(steps, func() error {
			return measurement.hostCountServerMemoryRound(point, round, server, programNames, seconds)
		})
	}
	return hostCountStepsRun(server, append(steps,
		func() error { _, err := server.hostCountServerProfileCommand("collect", ""); return err },
		func() error { return measurement.hostCountMomentWrite(point, "after-collection", server) },
		func() error {
			_, err := server.hostCountServerProfileCommand("heap", fmt.Sprintf("%s-%d-after-collection", point.hostCountPointWay, point.hostCountPointCount))
			return err
		},
		server.hostCountServerStop,
		func() error { return measurement.hostCountMomentWrite(point, "process-ended", nil) },
	))
}

// hostCountProcessMemoryMeasure follows the memory of processes or containers.
func hostCountProcessMemoryMeasure(measurement *hostCountMeasurement, point hostCountPoint) error {
	if err := measurement.hostCountMomentWrite(point, "before-start", nil); err != nil {
		return err
	}
	processes := make([]*hostCountProcess, point.hostCountPointCount)
	err := measurement.hostCountStageMeasure(point, "create-and-load-waiting", len(processes), 8, func(index int) (err error) {
		if processes[index], err = measurement.hostCountProcessStart(point, index, measurement.hostCountMeasurementPrograms.hostCountProgramsWait); err != nil {
			return err
		}
		if err := processes[index].hostCountProcessLoadedWait(); err != nil || index == 0 || index%32 != 0 {
			return err
		}
		return measurement.hostCountMemoryCheck(index, len(processes))
	})
	if err == nil {
		err = measurement.hostCountMomentWrite(point, "while-programs-run", nil)
	}
	endSignal := hostCountSignalTerminate
	if err != nil {
		endSignal = hostCountSignalKill
	}
	if endError := hostCountProcessesEnd(processes, endSignal); err == nil {
		err = endError
	}
	if err != nil {
		return err
	}
	return measurement.hostCountMomentsAfterRemoval(point, "", nil, hostCountSecondsAfterRemoval)
}
