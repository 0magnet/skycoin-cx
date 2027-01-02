package hostenvironmentcount

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

const (
	// hostCountSequentialMaximum is the most programs that run to their end one after the
	// other, as their time does not depend on the count.
	hostCountSequentialMaximum = 256
	// hostCountCreatesWhileRunning is how many more environments are made while all programs run.
	hostCountCreatesWhileRunning = 16
)

// hostCountServerOpen starts a server, connects its agents and makes count environments.
func (measurement *hostCountMeasurement) hostCountServerOpen(point hostCountPoint, agentCount int) (*hostCountServer, error) {
	options, count, startsAtOnce := measurement.hostCountMeasurementOptions, point.hostCountPointCount, point.hostCountPointStartsAtOnce
	var server *hostCountServer
	if err := measurement.hostCountStageMeasure(point, "server-start", 1, 1, func(int) (err error) {
		if server, err = hostCountServerStart(options, agentCount, count+hostCountCreatesWhileRunning); err != nil {
			return err
		}
		return server.hostCountServerAgentConnectAt(0)
	}); err != nil {
		return nil, err
	}
	server.hostCountServerHostStateGids = make([]int64, count)
	steps := []func() error{
		func() error { return measurement.hostCountMemoryMeasure(point, "server-started") },
		func() error {
			if agentCount == 1 {
				return nil
			}
			return errors.Join(measurement.hostCountStageMeasure(point, "agent-connect", agentCount-1, startsAtOnce, func(index int) error {
				return server.hostCountServerAgentConnectAt(index + 1)
			}), measurement.hostCountMemoryMeasure(point, "agents-connected"))
		},
		func() error {
			return measurement.hostCountStageMeasure(point, "environment-create", count, startsAtOnce, func(index int) (err error) {
				server.hostCountServerHostStateGids[index], err = server.hostCountServerAgentOf(index).hostCountServerAgentHostStateCreate(int64(index))
				return err
			})
		},
		func() error { return measurement.hostCountMemoryMeasure(point, "environments-created") },
	}
	return server, hostCountStepsRun(server, steps)
}

// hostCountStepsRun runs steps up to the first error, which ends the server.
func hostCountStepsRun(server *hostCountServer, steps []func() error) error {
	for _, step := range steps {
		if err := step(); err != nil {
			server.hostCountServerKill()
			return err
		}
	}
	return nil
}

// hostCountServerMeasure measures every stage of the environments in one server.
func hostCountServerMeasure(measurement *hostCountMeasurement, point hostCountPoint) error {
	agentCount := 1
	if point.hostCountPointWay == "server-agent-for-each-environment" {
		agentCount = point.hostCountPointCount
	}
	server, err := measurement.hostCountServerOpen(point, agentCount)
	if err != nil {
		return err
	}
	options, programs, count, startsAtOnce := measurement.hostCountMeasurementOptions, measurement.hostCountMeasurementPrograms, point.hostCountPointCount, point.hostCountPointStartsAtOnce
	programRuns := func(stageName string, runCount int, program hostCountProgram) error {
		return measurement.hostCountStageMeasure(point, stageName, runCount, startsAtOnce, func(index int) error {
			return server.hostCountServerAgentOf(index).hostCountServerAgentRun(server.hostCountServerHostStateGids[index], program)
		})
	}
	outputReads := func(stageName string, readCount int, program hostCountProgram) error {
		return measurement.hostCountStageMeasure(point, stageName, readCount, startsAtOnce, func(index int) error {
			printed, err := server.hostCountServerAgentOf(index).hostCountServerAgentPrintedRead(server.hostCountServerHostStateGids[index])
			if err == nil && printed != program.hostCountProgramOutputText {
				err = fmt.Errorf("a program printed %q, want %q", printed, program.hostCountProgramOutputText)
			}
			return err
		})
	}
	runCount := count
	if startsAtOnce == 1 {
		runCount = min(count, hostCountSequentialMaximum)
	}
	mark := func(moment string) func() error {
		return func() error { return server.hostCountServerProfileMark(moment) }
	}
	return hostCountStepsRun(server, []func() error{
		mark("environments-created"),
		func() error { return programRuns("load", count, programs.hostCountProgramsLoad) },
		func() error { return measurement.hostCountMemoryMeasure(point, "programs-loaded") },
		mark("programs-loaded"),
		func() error {
			if startsAtOnce == 1 || point.hostCountPointRepeat > 3 || count >= measurement.hostCountMeasurementEndlessCountLimit {
				return nil
			}
			return measurement.hostCountServerEndlessMeasure(point, server)
		},
		mark("programs-stopped"),
		func() error { return programRuns("load-and-compute", runCount, programs.hostCountProgramsCompute) },
		func() error { return outputReads("output-read", runCount, programs.hostCountProgramsCompute) },
		mark("programs-computed"),
		func() error { return programRuns("load-and-files", runCount, programs.hostCountProgramsFiles) },
		func() error { return outputReads("output-read-files", runCount, programs.hostCountProgramsFiles) },
		func() error { return measurement.hostCountMemoryMeasure(point, "programs-ended") },
		func() error {
			return measurement.hostCountStageMeasure(point, "environment-remove", count, startsAtOnce, func(index int) error {
				return server.hostCountServerAgentOf(index).hostCountServerAgentHostStateRemove(server.hostCountServerHostStateGids[index])
			})
		},
		func() error { return measurement.hostCountMemoryMeasure(point, "environments-removed") },
		mark("environments-removed"),
		func() error {
			time.Sleep(10 * time.Second)
			return measurement.hostCountMemoryWithCgroupMeasure(point, "environments-removed-10-seconds-ago")
		},
		func() error {
			if count < 1024 || point.hostCountPointRepeat > 1 || startsAtOnce == 1 || options.hostCountOptionsProfile {
				return nil
			}
			time.Sleep(290 * time.Second)
			return measurement.hostCountMemoryMeasure(point, "environments-removed-300-seconds-ago")
		},
		func() error {
			return measurement.hostCountStageMeasure(point, "server-stop", 1, 1, func(int) error { return server.hostCountServerStop() })
		},
	})
}

// hostCountServerEndlessStart starts wait.cx in every environment at once and waits until all
// run, or until the longest time for it is over.
func (measurement *hostCountMeasurement) hostCountServerEndlessStart(point hostCountPoint, server *hostCountServer) error {
	count, startTime := point.hostCountPointCount, time.Now()
	stageDuration := time.Duration(measurement.hostCountMeasurementOptions.hostCountOptionsStageSecondsMaximum) * time.Second
	if err := measurement.hostCountStageMeasure(point, "endless-program-start-command", count, count, func(index int) error {
		return server.hostCountServerAgentOf(index).hostCountServerAgentRunStart(server.hostCountServerHostStateGids[index], measurement.hostCountMeasurementPrograms.hostCountProgramsWait)
	}); err != nil {
		return err
	}
	loaded, err := server.hostCountServerProgramsLoadedWait(count, startTime.Add(stageDuration))
	if err != nil {
		return err
	}
	if loaded < count {
		return fmt.Errorf("%w: %d of %d endless programs run after %v", errHostCountLimit, loaded, count, time.Since(startTime).Round(time.Second))
	}
	elapsed := time.Since(startTime)
	return measurement.hostCountMeasurementResults.hostCountResultsStageWrite(point, "endless-programs-all-running", hostCountStage{[]time.Duration{elapsed}, elapsed, 0})
}

// hostCountServerEndlessMeasure measures the server while a program runs in every environment,
// and the stop of these programs.
func (measurement *hostCountMeasurement) hostCountServerEndlessMeasure(point hostCountPoint, server *hostCountServer) error {
	err := measurement.hostCountServerEndlessStart(point, server)
	if errors.Is(err, errHostCountLimit) {
		// The programs that run are stopped below, so the other stages go on.
		measurement.hostCountMeasurementEndlessCountLimit = point.hostCountPointCount
		err = measurement.hostCountMeasurementResults.hostCountResultsLimitWrite(point, err)
	}
	if err != nil {
		return err
	}
	if err := measurement.hostCountMemoryWithCgroupMeasure(point, "programs-running"); err != nil {
		return err
	}
	if err := server.hostCountServerProfileMark("programs-running"); err != nil {
		return err
	}
	moreHostStateGids := make([]int64, hostCountCreatesWhileRunning)
	if err := measurement.hostCountStageMeasure(point, "environment-create-while-all-run", len(moreHostStateGids), 1, func(index int) (err error) {
		moreHostStateGids[index], err = server.hostCountServerAgentOf(0).hostCountServerAgentHostStateCreate(0)
		return err
	}); err != nil {
		return err
	}
	if err := measurement.hostCountServerEndlessStop(point, server); err != nil {
		return err
	}
	for _, hostStateGid := range moreHostStateGids {
		if err := server.hostCountServerAgentOf(0).hostCountServerAgentHostStateRemove(hostStateGid); err != nil {
			return err
		}
	}
	return nil
}

// hostCountServerStopMeasure stops a server while programs run or wait for their compile.
func hostCountServerStopMeasure(measurement *hostCountMeasurement, point hostCountPoint) error {
	if point.hostCountPointStartsAtOnce == 1 {
		return nil
	}
	server, err := measurement.hostCountServerOpen(point, 1)
	if err != nil {
		return err
	}
	return hostCountStepsRun(server, []func() error{
		func() error {
			if point.hostCountPointWay == "server-stop-while-programs-run" {
				return measurement.hostCountServerEndlessStart(point, server)
			}
			var ended sync.WaitGroup
			startErrors := make([]error, point.hostCountPointCount)
			for index, hostStateGid := range server.hostCountServerHostStateGids {
				ended.Go(func() {
					startErrors[index] = server.hostCountServerAgentOf(index).hostCountServerAgentRunStart(hostStateGid, measurement.hostCountMeasurementPrograms.hostCountProgramsLoad)
				})
			}
			ended.Wait()
			return errors.Join(startErrors...)
		},
		func() error {
			return measurement.hostCountStageMeasure(point, "server-stop", 1, 1, func(int) error { return server.hostCountServerStop() })
		},
	})
}

// hostCountServerUsedAgainRounds is how often one server makes and removes all environments.
const hostCountServerUsedAgainRounds = 16

// hostCountServerUsedAgainMeasure looks for memory that a server keeps: it makes environments,
// runs a program in each and removes them, many times.
func hostCountServerUsedAgainMeasure(measurement *hostCountMeasurement, point hostCountPoint) error {
	if point.hostCountPointStartsAtOnce == 1 || point.hostCountPointRepeat > 1 {
		return nil
	}
	server, err := measurement.hostCountServerOpen(point, 1)
	if err != nil {
		return err
	}
	var steps []func() error
	for round := 1; round <= hostCountServerUsedAgainRounds; round++ {
		steps = append(steps, func() error {
			return measurement.hostCountStageMeasure(point, fmt.Sprintf("round-%02d", round), point.hostCountPointCount, point.hostCountPointStartsAtOnce, func(index int) (err error) {
				agent := server.hostCountServerAgentOf(index)
				hostStateGid := server.hostCountServerHostStateGids[index]
				if err := agent.hostCountServerAgentRun(hostStateGid, measurement.hostCountMeasurementPrograms.hostCountProgramsFiles); err != nil {
					return err
				}
				if err := agent.hostCountServerAgentHostStateRemove(hostStateGid); err != nil {
					return err
				}
				server.hostCountServerHostStateGids[index], err = agent.hostCountServerAgentHostStateCreate(int64(index))
				return err
			})
		}, func() error {
			return measurement.hostCountMemoryMeasure(point, fmt.Sprintf("round-%02d", round))
		}, func() error {
			if round != 1 && round != hostCountServerUsedAgainRounds {
				return nil
			}
			return server.hostCountServerProfileMark(fmt.Sprintf("round-%02d", round))
		})
	}
	return hostCountStepsRun(server, append(steps, server.hostCountServerStop))
}

// hostCountServerEndlessStop stops the programs in all environments at once and waits for their ends.
func (measurement *hostCountMeasurement) hostCountServerEndlessStop(point hostCountPoint, server *hostCountServer) error {
	return measurement.hostCountStageMeasure(point, "stop", point.hostCountPointCount, point.hostCountPointCount, func(index int) error {
		agent, hostStateGid := server.hostCountServerAgentOf(index), server.hostCountServerHostStateGids[index]
		if err := agent.hostCountServerAgentRunStop(hostStateGid); err != nil {
			return err
		}
		_, err := agent.hostCountServerAgentRunEndWait(hostStateGid)
		return err
	})
}
