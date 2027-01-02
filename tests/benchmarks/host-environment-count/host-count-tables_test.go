package hostenvironmentcount

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// hostCountTableKey names the repeats of one number.
type hostCountTableKey struct {
	hostCountTableKeyWay          string
	hostCountTableKeyCount        int
	hostCountTableKeyStartsAtOnce int
	hostCountTableKeyStage        string // or the moment of a memory number
	hostCountTableKeyColumn       string
}

// hostCountTableNumbers has the repeats of each number of the result files.
type hostCountTableNumbers map[hostCountTableKey][]float64

const hostCountPointColumnCount = 5

func (numbers hostCountTableNumbers) hostCountTableFileRead(filePath string) error {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}
	var columns []string
	for line := range strings.Lines(string(content)) {
		fields := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
		if columns == nil {
			columns = fields
			continue
		}
		count, countError := strconv.Atoi(fields[1])
		startsAtOnce, startsError := strconv.Atoi(fields[2])
		if countError != nil || startsError != nil {
			return fmt.Errorf("%s: %q", filePath, line)
		}
		for index := hostCountPointColumnCount; index < len(fields); index++ {
			if fields[index] == "" {
				continue
			}
			number, err := strconv.ParseFloat(fields[index], 64)
			if err != nil {
				return err
			}
			key := hostCountTableKey{fields[0], count, startsAtOnce, fields[4], columns[index]}
			numbers[key] = append(numbers[key], number)
		}
	}
	return nil
}

// hostCountTableCell returns the median of the repeats divided by divisor, with the smallest and
// the largest when they are more than a tenth apart from it, or - without a measurement.
func (numbers hostCountTableNumbers) hostCountTableCell(key hostCountTableKey, divisor float64) string {
	repeats := slices.Sorted(slices.Values(numbers[key]))
	if len(repeats) == 0 {
		return "-"
	}
	median := repeats[(len(repeats)-1)/2]
	text := hostCountNumberText(median / divisor)
	if first, last := repeats[0], repeats[len(repeats)-1]; first < median*0.9 || last > median*1.1 {
		text += " (" + hostCountNumberText(first/divisor) + " to " + hostCountNumberText(last/divisor) + ")"
	}
	return text
}

// hostCountNumberText writes three digits that count.
func hostCountNumberText(number float64) string {
	switch {
	case number >= 100 || number == 0:
		return strconv.FormatFloat(number, 'f', 0, 64)
	case number >= 10:
		return strconv.FormatFloat(number, 'f', 1, 64)
	}
	return strconv.FormatFloat(number, 'f', 2, 64)
}

// hostCountTablesWrite prints the tables of a folder of results: for each way and way to start,
// one line for each stage or moment and one column for each count.
func hostCountTablesWrite(arguments []string) error {
	if len(arguments) != 2 {
		return fmt.Errorf("tables takes the folder of the results and the counts, such as 1,16,256,4096")
	}
	counts, err := hostCountNumbersParse(arguments[1])
	if err != nil {
		return err
	}
	numbers := hostCountTableNumbers{}
	for _, fileName := range []string{hostCountStagesFileName, hostCountMemoryFileName} {
		if err := numbers.hostCountTableFileRead(filepath.Join(arguments[0], fileName)); err != nil {
			return err
		}
	}
	for _, table := range []struct {
		title   string
		column  string
		divisor float64
	}{
		{"Median milliseconds of one environment", "median_microseconds", 1000},
		{"99th percentile, milliseconds of one environment", "percentile_99_microseconds", 1000},
		{"Longest time of one environment in milliseconds", "maximum_microseconds", 1000},
		{"Milliseconds for all environments together", "total_microseconds", 1000},
		{"Processor milliseconds for all environments together", "cpu_microseconds_of_all", 1000},
		{"RSS of all processes in MiB", "rss_kibibytes", 1024},
		{"PSS of all processes in MiB", "pss_kibibytes", 1024},
		{"Memory of the kernel in MiB", "cgroup_kernel_kibibytes", 1024},
		{"Threads of all processes", "threads", 1},
		{"Open files of all processes", "open_files", 1},
	} {
		for _, startsAtOnce := range []int{1, 8} {
			for _, way := range hostCountWayNames(slices.Concat(hostCountWays, hostCountCauseWays)) {
				numbers.hostCountTableWrite(table.title, hostCountTableKey{hostCountTableKeyWay: way, hostCountTableKeyStartsAtOnce: startsAtOnce, hostCountTableKeyColumn: table.column}, counts, table.divisor)
			}
		}
	}
	return nil
}

// hostCountTableWrite prints one table for all stages of key, nothing without a number.
func (numbers hostCountTableNumbers) hostCountTableWrite(title string, key hostCountTableKey, counts []int, divisor float64) {
	var stages []string
	for found := range numbers {
		stage := found.hostCountTableKeyStage
		found.hostCountTableKeyStage, found.hostCountTableKeyCount = "", 0
		if found == key && !slices.Contains(stages, stage) {
			stages = append(stages, stage)
		}
	}
	if len(stages) == 0 {
		return
	}
	slices.Sort(stages)
	fmt.Printf("\n%s, %s, %d started at once\n\n| |", title, key.hostCountTableKeyWay, key.hostCountTableKeyStartsAtOnce)
	for _, count := range counts {
		fmt.Printf(" %d |", count)
	}
	fmt.Println("\n|---" + strings.Repeat("|---:", len(counts)) + "|")
	for _, stage := range stages {
		fmt.Printf("| %s |", stage)
		key.hostCountTableKeyStage = stage
		for _, count := range counts {
			key.hostCountTableKeyCount = count
			fmt.Printf(" %s |", numbers.hostCountTableCell(key, divisor))
		}
		fmt.Println()
	}
}
