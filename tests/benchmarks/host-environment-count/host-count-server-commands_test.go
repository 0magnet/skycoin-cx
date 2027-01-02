package hostenvironmentcount

import (
	"fmt"
	"net"
	"slices"
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	cxabihostserver "github.com/skycoin/skycoin-cx/t2-cx-operating-system-access-abi-server-for-several-agents"
)

// hostCountServerCommandsMeasure times each command of the server one after the other, without
// a program, and while a program runs in each environment for the way with that name.
func hostCountServerCommandsMeasure(measurement *hostCountMeasurement, point hostCountPoint) error {
	server, err := measurement.hostCountServerOpen(point, 2)
	if err != nil {
		return err
	}
	callCount := 4 * 1024
	return hostCountStepsRun(server, []func() error{
		func() error {
			if point.hostCountPointWay != "server-commands-while-programs-run" {
				return nil
			}
			callCount = 64
			return measurement.hostCountServerEndlessStart(point, server)
		},
		func() error { return measurement.hostCountServerCommandsCall(point, server, callCount) },
		server.hostCountServerStop,
	})
}

// hostCountServerCommandsCall runs a life of an environment callCount times and writes the time
// of each of its commands.
func (measurement *hostCountMeasurement) hostCountServerCommandsCall(point hostCountPoint, server *hostCountServer, callCount int) error {
	durations := map[string][]time.Duration{}
	agent := server.hostCountServerAgents[0]
	timed := func(name string, call func() error) error {
		startTime := time.Now()
		err := call()
		durations[name] = append(durations[name], time.Since(startTime))
		return err
	}
	for call := range callCount {
		var hostStateGid int64
		program := measurement.hostCountMeasurementPrograms.hostCountProgramsLoad
		for _, step := range []struct {
			name    string
			execute func() error
		}{
			{"host-state_create", func() (err error) {
				hostStateGid, err = agent.hostCountServerAgentHostStateCreate(int64(call))
				return err
			}},
			{"cx-ir-run_start-from-cx-source", func() error { return agent.hostCountServerAgentRunStart(hostStateGid, program) }},
			{"cx-ir-run_wait-for-exit-code, run goes on", func() error { _, err := agent.hostCountServerAgentRunEndWait(hostStateGid); return err }},
			{"cx-ir-run_wait-for-exit-code, run has ended", func() error { _, err := agent.hostCountServerAgentRunEndWait(hostStateGid); return err }},
			{"cx-ir-run_read-printed-bytes", func() error { _, err := agent.hostCountServerAgentPrintedRead(hostStateGid); return err }},
			{"cx-ir-run_stop", func() error { return agent.hostCountServerAgentRunStop(hostStateGid) }},
			{"host-state_remove", func() error { return agent.hostCountServerAgentHostStateRemove(hostStateGid) }},
		} {
			if err := timed(step.name, step.execute); err != nil {
				return fmt.Errorf("%s: %w", step.name, err)
			}
		}
		if err := server.hostCountServerAgents[1].hostCountServerAgentTcpSocket.Close(); err != nil {
			return err
		}
		identified, err := server.hostCountServerAgentIdentifyAgain()
		if err != nil {
			return err
		}
		durations["agent_identify-by-agent-key"] = append(durations["agent_identify-by-agent-key"], identified)
	}
	for name, times := range durations {
		var total time.Duration
		for _, duration := range times {
			total += duration
		}
		if err := measurement.hostCountMeasurementResults.hostCountResultsStageWrite(point, "command "+name, hostCountStage{times, total, 0}); err != nil {
			return err
		}
	}
	return nil
}

// hostCountServerAgentIdentifyAgain connects the second agent again and returns the time from
// its key to the answer, without the time to open the TCP connection.
func (server *hostCountServer) hostCountServerAgentIdentifyAgain() (time.Duration, error) {
	for deadline := time.Now().Add(time.Minute); ; {
		tcpSocket, err := net.Dial("tcp", server.hostCountServerAddress)
		if err != nil {
			return 0, err
		}
		agent := &hostCountServerAgent{hostCountServerAgentTcpSocket: tcpSocket, hostCountServerAgentExitCodeSenders: map[int64]chan cxabi.CxAbiCommandStructBytes{}}
		go agent.hostCountServerAgentOutputsRead()
		key := server.hostCountServerAgentKeys[1]
		startTime := time.Now()
		_, err = agent.hostCountServerAgentCommandExecute(cxabihostserver.CxAbiHostServerCommandStructTypeCodeAgentIdentifyByAgentKey, 0, key, int64(len(key)))
		duration := time.Since(startTime)
		if err == nil {
			server.hostCountServerAgents[1] = agent
			return duration, nil
		}
		// The server has not removed the old connection of this agent yet.
		if time.Now().After(deadline) {
			return 0, err
		}
		time.Sleep(time.Millisecond)
	}
}

// hostCountServerTraceMeasure writes an execution trace of the server while the programs start,
// and one while environments are made behind the programs that run.
func hostCountServerTraceMeasure(measurement *hostCountMeasurement, point hostCountPoint) error {
	server, err := measurement.hostCountServerOpen(point, 1)
	if err != nil {
		return err
	}
	command := func(command string, name string) func() error {
		return func() error { _, err := server.hostCountServerProfileCommand(command, name); return err }
	}
	return hostCountStepsRun(server, []func() error{
		command("cpu-stop", ""),
		command("trace-start", fmt.Sprintf("programs-start-%d", point.hostCountPointCount)),
		func() error { return measurement.hostCountServerEndlessStart(point, server) },
		command("trace-stop", ""),
		command("trace-start", fmt.Sprintf("environment-create-%d", point.hostCountPointCount)),
		func() error {
			return measurement.hostCountStageMeasure(point, "environment-create-while-all-run", hostCountCreatesWhileRunning, 1, func(int) error {
				_, err := server.hostCountServerAgents[0].hostCountServerAgentHostStateCreate(0)
				return err
			})
		},
		command("trace-stop", ""),
		func() error { return measurement.hostCountServerEndlessStop(point, server) },
		server.hostCountServerStop,
	})
}

// hostCountHostCommandRuns is how many runs of one program give one time each.
const hostCountHostCommandRuns = 128

// hostCountHostCommandsMeasure times the commands of cx-host-abi inside an environment. The
// clock there is not a real one, so the agent times whole runs with and without rounds.
func hostCountHostCommandsMeasure(measurement *hostCountMeasurement, point hostCountPoint) error {
	server, err := measurement.hostCountServerOpen(point, 1)
	if err != nil {
		return err
	}
	agent, hostStateGid := server.hostCountServerAgents[0], server.hostCountServerHostStateGids[0]
	runTimes := func(program hostCountProgram) ([]time.Duration, error) {
		var times []time.Duration
		for range hostCountHostCommandRuns {
			startTime := time.Now()
			if err := agent.hostCountServerAgentRun(hostStateGid, program); err != nil {
				return nil, err
			}
			times = append(times, time.Since(startTime))
			if printed, err := agent.hostCountServerAgentPrintedRead(hostStateGid); err != nil || printed != "errors 0\n" {
				return nil, fmt.Errorf("the program printed %q, %w", printed, err)
			}
		}
		return times, nil
	}
	for _, work := range hostCountHostCommandWorks {
		withoutRounds, err := runTimes(hostCountProgram{hostCountProgramSourceText: work.hostCountHostCommandWorkSourceText(0)})
		if err == nil {
			var times []time.Duration
			if times, err = runTimes(hostCountProgram{hostCountProgramSourceText: work.hostCountHostCommandWorkSourceText(work.hostCountHostCommandWorkRounds)}); err == nil {
				load := hostCountDurationAt(withoutRounds, 50)
				nanoseconds := make([]float64, len(times))
				for index := range times {
					nanoseconds[index] = float64(times[index]-load) / float64(work.hostCountHostCommandWorkRounds)
				}
				slices.Sort(nanoseconds)
				err = measurement.hostCountMeasurementResults.hostCountResultsLineWrite("host-commands.tsv", "rounds\truns\tmedian_nanoseconds\tpercentile_99_nanoseconds\tmaximum_nanoseconds", point, work.hostCountHostCommandWorkName,
					fmt.Sprintf("%d\t%d\t%.1f\t%.1f\t%.1f", work.hostCountHostCommandWorkRounds, len(nanoseconds), nanoseconds[len(nanoseconds)/2], nanoseconds[(len(nanoseconds)*99+99)/100-1], nanoseconds[len(nanoseconds)-1]))
			}
		}
		if err != nil {
			server.hostCountServerKill()
			return fmt.Errorf("%s: %w", work.hostCountHostCommandWorkName, err)
		}
	}
	return server.hostCountServerStop()
}

// hostCountServerSameProgramMeasure runs the program that computes count times in one
// environment, one run after the other, and writes the time of each.
func hostCountServerSameProgramMeasure(measurement *hostCountMeasurement, point hostCountPoint) error {
	server, err := measurement.hostCountServerOpen(hostCountPoint{point.hostCountPointWay, 1, 1, point.hostCountPointRepeat}, 1)
	if err != nil {
		return err
	}
	var steps []func() error
	for run := range point.hostCountPointCount {
		steps = append(steps, func() error {
			startTime := time.Now()
			if err := server.hostCountServerAgents[0].hostCountServerAgentRun(server.hostCountServerHostStateGids[0], measurement.hostCountMeasurementPrograms.hostCountProgramsCompute); err != nil {
				return err
			}
			duration := time.Since(startTime)
			numbers, err := server.hostCountServerProfileCommand("numbers", "")
			if err != nil {
				return err
			}
			return measurement.hostCountMeasurementResults.hostCountResultsLineWrite("runs.tsv", "microseconds\t"+hostCountServerRuntimeColumns, point, fmt.Sprintf("run-%04d", run+1), fmt.Sprintf("%d\t%s", duration.Microseconds(), numbers))
		})
	}
	return hostCountStepsRun(server, append(steps, server.hostCountServerStop))
}
