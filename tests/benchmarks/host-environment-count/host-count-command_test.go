// Package hostenvironmentcount measures what 1 to 4096 environments for CX programs cost in
// time and memory: in one cx abi-host-server, as processes and as containers, see README.md.
package hostenvironmentcount

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

const hostCountMaximum = 4 * 1024

// TestMain runs the benchmark when its first argument is measure, the table writer for
// tables and the server of a profile for server-with-profile. go test alone does nothing.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 {
		var run func([]string) error
		switch os.Args[1] {
		case "measure":
			run = hostCountMeasure
		case "tables":
			run = hostCountTablesWrite
		case hostCountServerWithProfileCommand:
			run = hostCountServerWithProfileRun
		}
		if run != nil {
			if err := run(os.Args[2:]); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		}
	}
	os.Exit(m.Run())
}

// hostCountOptions are the flags of measure.
type hostCountOptions struct {
	hostCountOptionsCxPath              string
	hostCountOptionsProgramsFolderPath  string
	hostCountOptionsResultsFolderPath   string
	hostCountOptionsWays                []string
	hostCountOptionsCounts              []int
	hostCountOptionsStartsAtOnce        []int
	hostCountOptionsRepeatCount         int
	hostCountOptionsMemoryMaximumBytes  int64
	hostCountOptionsStageSecondsMaximum int
	hostCountOptionsProfile             bool
	hostCountOptionsEndlessCountLimit   int
}

func hostCountOptionsParse(arguments []string) (hostCountOptions, error) {
	var options hostCountOptions
	commandLine := flag.NewFlagSet("measure", flag.ContinueOnError)
	commandLine.StringVar(&options.hostCountOptionsCxPath, "cx", "bin/cx", "cx of make build, which carries the runners of serialized programs")
	commandLine.StringVar(&options.hostCountOptionsProgramsFolderPath, "programs", "tests/benchmarks/host-environment-count/programs", "folder of the CX programs")
	commandLine.StringVar(&options.hostCountOptionsResultsFolderPath, "results", "", "folder for the results and the folders of the processes")
	ways := commandLine.String("ways", strings.Join(hostCountWayNames(hostCountWays), ","), "what to measure")
	counts := commandLine.String("counts", "1,2,4,8,16,32,64,128,256,512,1024,2048,4096", "counts of environments")
	startsAtOnce := commandLine.String("starts-at-once", "1,8", "how many environments are started at the same time")
	commandLine.IntVar(&options.hostCountOptionsRepeatCount, "repeats", 0, "measurements of each point, 0 for 5 up to 256 environments and 3 above")
	memoryGibibytes := commandLine.Int("memory-gibibytes", 20, "a way ends before the count that would need more memory")
	commandLine.IntVar(&options.hostCountOptionsStageSecondsMaximum, "stage-seconds", 256, "longest time for the start of all endless programs")
	commandLine.IntVar(&options.hostCountOptionsEndlessCountLimit, "endless-count-limit", 1024, "counts from this one on leave out the programs without end in the server")
	commandLine.BoolVar(&options.hostCountOptionsProfile, "profile", false, "run the server with profiles, which go to the folder of the results")
	if err := commandLine.Parse(arguments); err != nil {
		return options, err
	}
	options.hostCountOptionsMemoryMaximumBytes = int64(*memoryGibibytes) << 30
	options.hostCountOptionsWays = strings.Split(*ways, ",")
	var err error
	if options.hostCountOptionsCounts, err = hostCountNumbersParse(*counts); err != nil {
		return options, err
	}
	if options.hostCountOptionsStartsAtOnce, err = hostCountNumbersParse(*startsAtOnce); err != nil {
		return options, err
	}
	if options.hostCountOptionsResultsFolderPath == "" {
		return options, fmt.Errorf("give a folder with --results")
	}
	return options, nil
}

func hostCountNumbersParse(text string) ([]int, error) {
	var numbers []int
	for _, numberText := range strings.Split(text, ",") {
		number, err := strconv.Atoi(numberText)
		if err != nil || number < 1 || number > hostCountMaximum {
			return nil, fmt.Errorf("%q is not a number from 1 to %d", numberText, hostCountMaximum)
		}
		numbers = append(numbers, number)
	}
	return numbers, nil
}
