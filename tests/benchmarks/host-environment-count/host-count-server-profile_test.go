package hostenvironmentcount

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"runtime/trace"
	"strings"
)

// hostCountServerProfileControl executes the commands of the benchmark inside a server that
// runs with profiles.
type hostCountServerProfileControl struct {
	hostCountServerProfileControlFolderPath string
	hostCountServerProfileControlFile       *os.File
}

// hostCountServerRuntimeColumns names the numbers of hostCountServerRuntimeText.
const hostCountServerRuntimeColumns = "goroutines\theap_objects_kibibytes\theap_pages_in_use_kibibytes\theap_pages_free_kibibytes\theap_pages_returned_kibibytes\theap_next_collection_kibibytes\tgoroutine_stacks_kibibytes\tcollections"

func hostCountServerRuntimeText() string {
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)
	return fmt.Sprintf("%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d", runtime.NumGoroutine(), memory.HeapAlloc>>10, memory.HeapInuse>>10, (memory.HeapIdle-memory.HeapReleased)>>10, memory.HeapReleased>>10, memory.NextGC>>10, memory.StackInuse>>10, memory.NumGC)
}

func (control *hostCountServerProfileControl) hostCountServerProfileControlFileCreate(kind string, name string) (*os.File, error) {
	return os.Create(filepath.Join(control.hostCountServerProfileControlFolderPath, fmt.Sprintf("server-%d-%s-%s", os.Getpid(), name, kind)))
}

// hostCountServerProfileControlExecute executes one command. A command that is not in the
// switch is the name of a profile of Go, such as heap.
func (control *hostCountServerProfileControl) hostCountServerProfileControlExecute(command string, name string) (answer string, err error) {
	switch command {
	case "numbers":
	case "collect":
		runtime.GC()
		runtime.GC()
	case "cpu-start", "trace-start":
		if control.hostCountServerProfileControlFile, err = control.hostCountServerProfileControlFileCreate(strings.TrimSuffix(command, "-start"), name); err != nil {
			return "", err
		}
		if command == "trace-start" {
			err = trace.Start(control.hostCountServerProfileControlFile)
		} else {
			err = pprof.StartCPUProfile(control.hostCountServerProfileControlFile)
		}
	case "cpu-stop":
		pprof.StopCPUProfile()
		err = control.hostCountServerProfileControlFile.Close()
	case "trace-stop":
		trace.Stop()
		err = control.hostCountServerProfileControlFile.Close()
	default:
		var file *os.File
		if file, err = control.hostCountServerProfileControlFileCreate(command, name); err == nil {
			err = errors.Join(pprof.Lookup(command).WriteTo(file, 0), file.Close())
		}
	}
	return hostCountServerRuntimeText(), err
}

// hostCountServerProfileCommand gives command to a server with profiles and returns the
// numbers of its Go runtime, "" from a server without profiles.
func (server *hostCountServer) hostCountServerProfileCommand(command string, name string) (string, error) {
	if server.hostCountServerProfileInput == nil {
		return "", nil
	}
	if _, err := fmt.Fprintln(server.hostCountServerProfileInput, command, name); err != nil {
		return "", err
	}
	if !server.hostCountServerOutputLines.Scan() {
		return "", errHostCountServerConnectionEnded
	}
	answer := server.hostCountServerOutputLines.Text()
	if strings.Count(answer, "\t") != strings.Count(hostCountServerRuntimeColumns, "\t") {
		return "", errors.New(answer)
	}
	return answer, nil
}

// hostCountServerProfileMark ends the processor profile of the last stages and writes the
// other profiles of this moment.
func (server *hostCountServer) hostCountServerProfileMark(moment string) error {
	for _, command := range []string{"cpu-stop", "heap", "goroutine", "mutex"} {
		if _, err := server.hostCountServerProfileCommand(command, "before-"+moment); err != nil {
			return err
		}
	}
	_, err := server.hostCountServerProfileCommand("cpu-start", "after-"+moment)
	return err
}
