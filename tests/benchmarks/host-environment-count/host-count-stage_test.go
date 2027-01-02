package hostenvironmentcount

import (
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

// hostCountStage is the time of one stage, for each environment and for all together.
type hostCountStage struct {
	hostCountStageDurations      []time.Duration
	hostCountStageTotal          time.Duration
	hostCountStageCpuNanoseconds int64
}

// hostCountStageMeasure calls step for each environment from startsAtOnce goroutines and
// writes the times of the stage.
func (measurement *hostCountMeasurement) hostCountStageMeasure(point hostCountPoint, stageName string, count int, startsAtOnce int, step func(index int) error) error {
	stage := hostCountStage{hostCountStageDurations: make([]time.Duration, count)}
	stepErrors := make([]error, count)
	var next atomic.Int64
	var failed atomic.Bool
	var ended sync.WaitGroup
	cpuStart := measurement.hostCountMeasurementCgroup.hostCountCgroupOthersCpuNanosecondsRead()
	startTime := time.Now()
	for range min(startsAtOnce, count) {
		ended.Go(func() {
			for index := int(next.Add(1)) - 1; index < count && !failed.Load(); index = int(next.Add(1)) - 1 {
				stepStart := time.Now()
				if stepErrors[index] = step(index); stepErrors[index] != nil {
					failed.Store(true)
				}
				stage.hostCountStageDurations[index] = time.Since(stepStart)
			}
		})
	}
	ended.Wait()
	stage.hostCountStageTotal = time.Since(startTime)
	stage.hostCountStageCpuNanoseconds = measurement.hostCountMeasurementCgroup.hostCountCgroupOthersCpuNanosecondsRead() - cpuStart
	for _, err := range stepErrors {
		if err != nil {
			return err
		}
	}
	return measurement.hostCountMeasurementResults.hostCountResultsStageWrite(point, stageName, stage)
}

// hostCountDurationAt returns the smallest time that is not below percent of the times.
func hostCountDurationAt(durations []time.Duration, percent int) time.Duration {
	sorted := slices.Sorted(slices.Values(durations))
	return sorted[max(0, (len(sorted)*percent+99)/100-1)]
}
