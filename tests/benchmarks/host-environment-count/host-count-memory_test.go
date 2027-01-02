package hostenvironmentcount

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// hostCountCgroup is the control group of the benchmark and all its processes. It counts the
// memory that the kernel holds for them too.
type hostCountCgroup struct {
	hostCountCgroupFolderPath string
}

// hostCountCgroupMemory is the memory of a control group without the file cache.
type hostCountCgroupMemory struct {
	hostCountCgroupMemoryProgramBytes int64
	hostCountCgroupMemoryKernelBytes  int64
	hostCountCgroupMemorySocketBytes  int64
}

func (memory hostCountCgroupMemory) hostCountCgroupMemorySumBytes() int64 {
	return memory.hostCountCgroupMemoryProgramBytes + memory.hostCountCgroupMemoryKernelBytes + memory.hostCountCgroupMemorySocketBytes
}

func hostCountCgroupOpen() (hostCountCgroup, error) {
	content, err := os.ReadFile("/proc/self/cgroup")
	_, groupPath, found := strings.Cut(strings.TrimSpace(string(content)), "0::")
	if err != nil || !found {
		return hostCountCgroup{}, fmt.Errorf("no control group of version 2: %q, %v", content, err)
	}
	return hostCountCgroup{filepath.Join("/sys/fs/cgroup", groupPath)}, nil
}

// hostCountCgroupNumbersRead reads a file with one name and one number in each line.
func (cgroup hostCountCgroup) hostCountCgroupNumbersRead(fileName string) (map[string]int64, error) {
	content, err := os.ReadFile(filepath.Join(cgroup.hostCountCgroupFolderPath, fileName))
	if err != nil {
		return nil, err
	}
	numbers := map[string]int64{}
	for line := range strings.Lines(string(content)) {
		name, numberText, _ := strings.Cut(strings.TrimSpace(line), " ")
		if numbers[name], err = strconv.ParseInt(numberText, 10, 64); err != nil {
			return nil, err
		}
	}
	return numbers, nil
}

// hostCountCgroupMemoryRead returns the memory of all processes but the benchmark itself.
func (cgroup hostCountCgroup) hostCountCgroupMemoryRead() (hostCountCgroupMemory, error) {
	numbers, err := cgroup.hostCountCgroupNumbersRead("memory.stat")
	if err != nil {
		return hostCountCgroupMemory{}, err
	}
	status, err := os.ReadFile("/proc/self/status")
	benchmarkBytes := hostCountStatusNumberRead(status, "RssAnon:") << 10
	return hostCountCgroupMemory{numbers["anon"] + numbers["shmem"] - benchmarkBytes, numbers["kernel"], numbers["sock"]}, err
}

// hostCountCgroupOthersCpuNanosecondsRead is the processor time of the whole control group
// without the benchmark itself, 0 when it cannot be read.
func (cgroup hostCountCgroup) hostCountCgroupOthersCpuNanosecondsRead() int64 {
	numbers, err := cgroup.hostCountCgroupNumbersRead("cpu.stat")
	var usage syscall.Rusage
	if err != nil || syscall.Getrusage(syscall.RUSAGE_SELF, &usage) != nil {
		return 0
	}
	return numbers["usage_usec"]*1000 - usage.Utime.Nano() - usage.Stime.Nano()
}

// hostCountProcessesMemory is the sum over the processes that the benchmark started.
type hostCountProcessesMemory struct {
	hostCountProcessesMemoryProcesses    int
	hostCountProcessesMemoryThreads      int
	hostCountProcessesMemoryOpenFiles    int
	hostCountProcessesMemoryRssKibibytes int64
	hostCountProcessesMemoryPssKibibytes int64
}

// hostCountProcessIdentifiersRead returns every process below the benchmark.
func hostCountProcessIdentifiersRead() ([]int, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}
	children := map[int][]int{}
	for _, entry := range entries {
		identifier, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		content, err := os.ReadFile(filepath.Join("/proc", entry.Name(), "stat"))
		if err != nil {
			continue // The process ended.
		}
		fields := bytes.Fields(content[bytes.LastIndexByte(content, ')')+1:])
		parent, err := strconv.Atoi(string(fields[1]))
		if err != nil {
			return nil, err
		}
		children[parent] = append(children[parent], identifier)
	}
	identifiers := children[os.Getpid()]
	for index := 0; index < len(identifiers); index++ {
		identifiers = append(identifiers, children[identifiers[index]]...)
	}
	return identifiers, nil
}

func hostCountProcessesMemoryRead() (hostCountProcessesMemory, error) {
	var memory hostCountProcessesMemory
	identifiers, err := hostCountProcessIdentifiersRead()
	if err != nil {
		return memory, err
	}
	for _, identifier := range identifiers {
		folderPath := filepath.Join("/proc", strconv.Itoa(identifier))
		usage, err := os.ReadFile(filepath.Join(folderPath, "smaps_rollup"))
		if err != nil {
			return memory, err
		}
		status, err := os.ReadFile(filepath.Join(folderPath, "status"))
		if err != nil {
			return memory, err
		}
		openFiles, err := os.ReadDir(filepath.Join(folderPath, "fd"))
		if err != nil {
			return memory, err
		}
		memory.hostCountProcessesMemoryProcesses++
		memory.hostCountProcessesMemoryOpenFiles += len(openFiles)
		memory.hostCountProcessesMemoryThreads += int(hostCountStatusNumberRead(status, "Threads:"))
		memory.hostCountProcessesMemoryRssKibibytes += hostCountStatusNumberRead(usage, "Rss:")
		memory.hostCountProcessesMemoryPssKibibytes += hostCountStatusNumberRead(usage, "Pss:")
	}
	return memory, nil
}

// hostCountStatusNumberRead returns the number after name in a file of /proc, 0 without one.
func hostCountStatusNumberRead(content []byte, name string) int64 {
	for line := range bytes.Lines(content) {
		if rest, found := bytes.CutPrefix(line, []byte(name)); found {
			number, err := strconv.ParseInt(string(bytes.Fields(rest)[0]), 10, 64)
			if err == nil {
				return number
			}
		}
	}
	return 0
}

// hostCountCgroupSettleWait is longer than the 2 seconds after which the kernel adds up the
// numbers of a control group.
const hostCountCgroupSettleWait = 2100 * time.Millisecond

// hostCountMemoryMeasure writes the memory at one moment.
func (measurement *hostCountMeasurement) hostCountMemoryMeasure(point hostCountPoint, moment string) error {
	return measurement.hostCountMemoryWrite(point, moment, "\t\t")
}

// hostCountMemoryWithCgroupMeasure also writes what the control group got since the start of the
// point, which includes the memory of the kernel.
func (measurement *hostCountMeasurement) hostCountMemoryWithCgroupMeasure(point hostCountPoint, moment string) error {
	time.Sleep(hostCountCgroupSettleWait)
	now, err := measurement.hostCountMeasurementCgroup.hostCountCgroupMemoryRead()
	if err != nil {
		return err
	}
	start := measurement.hostCountMeasurementMemoryStart
	return measurement.hostCountMemoryWrite(point, moment, fmt.Sprintf("%d\t%d\t%d", (now.hostCountCgroupMemoryProgramBytes-start.hostCountCgroupMemoryProgramBytes)>>10,
		(now.hostCountCgroupMemoryKernelBytes-start.hostCountCgroupMemoryKernelBytes)>>10, (now.hostCountCgroupMemorySocketBytes-start.hostCountCgroupMemorySocketBytes)>>10))
}

func (measurement *hostCountMeasurement) hostCountMemoryWrite(point hostCountPoint, moment string, cgroupColumns string) error {
	processes, err := hostCountProcessesMemoryRead()
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(measurement.hostCountMeasurementResults.hostCountResultsMemory, "%s\t%s\t%d\t%d\t%d\t%d\t%d\t%s\n", point.hostCountPointColumnsText(), moment,
		processes.hostCountProcessesMemoryProcesses, processes.hostCountProcessesMemoryThreads, processes.hostCountProcessesMemoryOpenFiles, processes.hostCountProcessesMemoryRssKibibytes, processes.hostCountProcessesMemoryPssKibibytes, cgroupColumns)
	return err
}
