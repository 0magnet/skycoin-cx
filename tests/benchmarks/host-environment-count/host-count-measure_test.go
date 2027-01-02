package hostenvironmentcount

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// errHostCountLimit ends a way at a count, which is a result and not a failure.
var errHostCountLimit = errors.New("limit")

// hostCountPoint is one measurement of one way at one count.
type hostCountPoint struct {
	hostCountPointWay          string
	hostCountPointCount        int
	hostCountPointStartsAtOnce int
	hostCountPointRepeat       int
}

// hostCountMeasurement is what every way uses: the options, the programs and the results.
type hostCountMeasurement struct {
	hostCountMeasurementOptions  hostCountOptions
	hostCountMeasurementPrograms hostCountPrograms
	hostCountMeasurementResults  *hostCountResults
	hostCountMeasurementCgroup   hostCountCgroup
	// hostCountMeasurementMemoryStart is the memory of the control group before a point.
	hostCountMeasurementMemoryStart hostCountCgroupMemory
	// hostCountMeasurementEndlessCountLimit is the option, or the smallest count whose programs did not
	// all run in time. Counts from this one on leave out the stage.
	hostCountMeasurementEndlessCountLimit int
}

// hostCountWay is one way with the function that measures it once at one count.
type hostCountWay struct {
	hostCountWayName    string
	hostCountWayMeasure func(*hostCountMeasurement, hostCountPoint) error
}

// hostCountWays are the ways to run many CX programs, in the order of their measurement.
var hostCountWays = []hostCountWay{
	{"server-one-agent", hostCountServerMeasure},
	{"server-agent-for-each-environment", hostCountServerMeasure},
	{"server-stop-while-programs-run", hostCountServerStopMeasure},
	{"server-stop-while-programs-load", hostCountServerStopMeasure},
	{"server-used-again", hostCountServerUsedAgainMeasure},
	{"process-with-cx-source", hostCountProcessMeasure},
	{"process-with-serialized-program", hostCountProcessMeasure},
	{"container-with-cx-source", hostCountProcessMeasure},
	{"container-with-serialized-program", hostCountProcessMeasure},
}

// hostCountCauseWays run only when --ways names them. They look for the causes of what the other
// ways show, and the ones with a server need --profile.
var hostCountCauseWays = []hostCountWay{
	{"server-memory-over-time", hostCountServerMemoryMeasure},
	{"server-memory-only-load", hostCountServerMemoryMeasure},
	{"server-memory-only-wait", hostCountServerMemoryMeasure},
	{"server-memory-only-compute", hostCountServerMemoryMeasure},
	{"server-memory-only-files", hostCountServerMemoryMeasure},
	{"process-memory-over-time", hostCountProcessMemoryMeasure},
	{"container-memory-over-time", hostCountProcessMemoryMeasure},
	{"server-trace-while-programs-run", hostCountServerTraceMeasure},
	{"server-commands", hostCountServerCommandsMeasure},
	{"server-commands-while-programs-run", hostCountServerCommandsMeasure},
	{"server-host-commands", hostCountHostCommandsMeasure},
	{"server-same-program-again", hostCountServerSameProgramMeasure},
	{"server-teardown", hostCountServerTeardownMeasure},
	{"process-teardown", hostCountProcessTeardownMeasure},
	{"container-teardown", hostCountProcessTeardownMeasure},
}

func hostCountWayNames(ways []hostCountWay) []string {
	var names []string
	for _, way := range ways {
		names = append(names, way.hostCountWayName)
	}
	return names
}

func hostCountMeasure(arguments []string) error {
	options, err := hostCountOptionsParse(arguments)
	if err != nil {
		return err
	}
	for _, folderPath := range []*string{&options.hostCountOptionsCxPath, &options.hostCountOptionsResultsFolderPath, &options.hostCountOptionsProgramsFolderPath} {
		if *folderPath, err = filepath.Abs(*folderPath); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(options.hostCountOptionsResultsFolderPath, 0o755); err != nil {
		return err
	}
	measurement := &hostCountMeasurement{hostCountMeasurementOptions: options, hostCountMeasurementEndlessCountLimit: options.hostCountOptionsEndlessCountLimit}
	if measurement.hostCountMeasurementCgroup, err = hostCountCgroupOpen(); err != nil {
		return err
	}
	if measurement.hostCountMeasurementPrograms, err = hostCountProgramsBuild(options); err != nil {
		return err
	}
	if measurement.hostCountMeasurementResults, err = hostCountResultsCreate(options.hostCountOptionsResultsFolderPath); err != nil {
		return err
	}
	for _, way := range slices.Concat(hostCountWays, hostCountCauseWays) {
		if !slices.Contains(options.hostCountOptionsWays, way.hostCountWayName) {
			continue
		}
		for _, startsAtOnce := range options.hostCountOptionsStartsAtOnce {
			if err := measurement.hostCountWayRun(way.hostCountWayName, startsAtOnce, way.hostCountWayMeasure); err != nil {
				return err
			}
		}
	}
	return measurement.hostCountMeasurementResults.hostCountResultsClose()
}

// hostCountWayRun measures one way from the smallest count to the largest, or to its limit.
func (measurement *hostCountMeasurement) hostCountWayRun(wayName string, startsAtOnce int, measure func(*hostCountMeasurement, hostCountPoint) error) error {
	for _, count := range measurement.hostCountMeasurementOptions.hostCountOptionsCounts {
		repeatCount := measurement.hostCountMeasurementOptions.hostCountOptionsRepeatCount
		if repeatCount == 0 {
			repeatCount = 5
			if count > 256 {
				repeatCount = 3
			}
		}
		for repeat := 1; repeat <= repeatCount; repeat++ {
			point := hostCountPoint{wayName, count, startsAtOnce, repeat}
			var err error
			time.Sleep(hostCountCgroupSettleWait)
			if measurement.hostCountMeasurementMemoryStart, err = measurement.hostCountMeasurementCgroup.hostCountCgroupMemoryRead(); err != nil {
				return err
			}
			startTime := time.Now()
			err = measure(measurement, point)
			fmt.Printf("%s %s count %d, %d at once, repeat %d: %.1f s, %v\n", time.Now().Format(time.TimeOnly), wayName, count, startsAtOnce, repeat, time.Since(startTime).Seconds(), err)
			if errors.Is(err, errHostCountLimit) {
				return measurement.hostCountMeasurementResults.hostCountResultsLimitWrite(point, err)
			}
			if err != nil {
				return fmt.Errorf("%s with count %d: %w", wayName, count, err)
			}
		}
	}
	return nil
}

// hostCountMemoryCheck returns a limit when the memory used since the start of the point, for
// reached of count environments, shows that count does not fit.
func (measurement *hostCountMeasurement) hostCountMemoryCheck(reached int, count int) error {
	memory, err := measurement.hostCountMeasurementCgroup.hostCountCgroupMemoryRead()
	if err != nil {
		return err
	}
	used := memory.hostCountCgroupMemorySumBytes() - measurement.hostCountMeasurementMemoryStart.hostCountCgroupMemorySumBytes()
	maximum := measurement.hostCountMeasurementOptions.hostCountOptionsMemoryMaximumBytes
	if needed := used / int64(reached) * int64(count); used > maximum || reached >= 64 && needed > maximum {
		return fmt.Errorf("%w: %d environments use %d MiB, so %d need about %d MiB, more than %d MiB", errHostCountLimit, reached, used>>20, count, needed>>20, maximum>>20)
	}
	return nil
}
