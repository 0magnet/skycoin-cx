package hostenvironmentcount

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	hostCountStagesFileName = "stages.tsv"
	hostCountMemoryFileName = "memory.tsv"
	hostCountLimitsFileName = "limits.tsv"
	hostCountPointColumns   = "way\tcount\tstarts_at_once\trepeat\t"
)

// hostCountResults are the three files of raw results. Each line is written at once, so the
// results up to a power cut stay.
type hostCountResults struct {
	hostCountResultsStages *os.File
	hostCountResultsMemory *os.File
	hostCountResultsLimits *os.File
	// hostCountResultsMore has the files that only some ways write, by name.
	hostCountResultsMore       map[string]*os.File
	hostCountResultsFolderPath string
}

func hostCountResultsCreate(folderPath string) (*hostCountResults, error) {
	results := &hostCountResults{hostCountResultsMore: map[string]*os.File{}, hostCountResultsFolderPath: folderPath}
	for _, file := range []struct {
		target  **os.File
		name    string
		columns string
	}{
		{&results.hostCountResultsStages, hostCountStagesFileName, hostCountPointColumns + "stage\tmeasured_count\ttotal_microseconds\tmedian_microseconds\tpercentile_99_microseconds\tmaximum_microseconds\tcpu_microseconds_of_all\n"},
		{&results.hostCountResultsMemory, hostCountMemoryFileName, hostCountPointColumns + "moment\tprocesses\tthreads\topen_files\trss_kibibytes\tpss_kibibytes\tcgroup_program_kibibytes\tcgroup_kernel_kibibytes\tcgroup_socket_kibibytes\n"},
		{&results.hostCountResultsLimits, hostCountLimitsFileName, hostCountPointColumns + "reason\n"},
	} {
		created, err := os.Create(filepath.Join(folderPath, file.name))
		if err != nil {
			return nil, err
		}
		if _, err := created.WriteString(file.columns); err != nil {
			return nil, err
		}
		*file.target = created
	}
	return results, nil
}

func (results *hostCountResults) hostCountResultsClose() error {
	return errors.Join(results.hostCountResultsStages.Close(), results.hostCountResultsMemory.Close(), results.hostCountResultsLimits.Close())
}

func (point hostCountPoint) hostCountPointColumnsText() string {
	return fmt.Sprintf("%s\t%d\t%d\t%d", point.hostCountPointWay, point.hostCountPointCount, point.hostCountPointStartsAtOnce, point.hostCountPointRepeat)
}

func (results *hostCountResults) hostCountResultsStageWrite(point hostCountPoint, stageName string, stage hostCountStage) error {
	microseconds := func(duration time.Duration) float64 { return float64(duration) / float64(time.Microsecond) }
	durations := stage.hostCountStageDurations
	_, err := fmt.Fprintf(results.hostCountResultsStages, "%s\t%s\t%d\t%.1f\t%.1f\t%.1f\t%.1f\t%.0f\n", point.hostCountPointColumnsText(), stageName, len(durations), microseconds(stage.hostCountStageTotal),
		microseconds(hostCountDurationAt(durations, 50)), microseconds(hostCountDurationAt(durations, 99)), microseconds(hostCountDurationAt(durations, 100)), float64(stage.hostCountStageCpuNanoseconds)/1000)
	return err
}

func (results *hostCountResults) hostCountResultsLimitWrite(point hostCountPoint, reason error) error {
	_, err := fmt.Fprintf(results.hostCountResultsLimits, "%s\t%v\n", point.hostCountPointColumnsText(), reason)
	return err
}

// hostCountResultsLineWrite adds one line to fileName, which it creates with its columns.
func (results *hostCountResults) hostCountResultsLineWrite(fileName string, columns string, point hostCountPoint, moment string, numbers string) error {
	file := results.hostCountResultsMore[fileName]
	if file == nil {
		created, err := os.Create(filepath.Join(results.hostCountResultsFolderPath, fileName))
		if err != nil {
			return err
		}
		file, results.hostCountResultsMore[fileName] = created, created
		if _, err := fmt.Fprintf(file, "%smoment\t%s\n", hostCountPointColumns, columns); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(file, "%s\t%s\t%s\n", point.hostCountPointColumnsText(), moment, numbers)
	return err
}
