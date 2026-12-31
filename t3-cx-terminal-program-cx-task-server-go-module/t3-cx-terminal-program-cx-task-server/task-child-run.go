package cxtaskserver

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"
	hostpath "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-validated-host-paths"
	sandboxfiles "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t2-cx-operating-system-access-file-system-on-disk-or-in-browser"
	cx "github.com/skycoin/skycoin-cx/t3-cx-terminal-program-cx-command-line"
)

// TaskChildCommandWord is the first argument of the child of a task.
const TaskChildCommandWord = "cxos-task-child"

// taskChildCountReportMilliseconds is how often a child reports the read
// and written counts of its open files.
const taskChildCountReportMilliseconds = 200

// TaskChildRun runs the program of a task when arguments, the arguments of
// the process without its name, start with TaskChildCommandWord, and
// returns its exit code and true. Otherwise it returns false at once. A
// program that serves a TaskServer calls it first thing in main and exits
// with the code when it returns true.
//
// The child writes childEvent lines on os.Stdout and stops the program when
// os.Stdin closes.
func TaskChildRun(arguments []string) (code int, child bool) {
	if len(arguments) == 0 || arguments[0] != TaskChildCommandWord {
		return 0, false
	}
	if len(arguments) < 4 {
		fmt.Fprintln(os.Stderr, "cxos: a task child takes the file system, the sandbox folder and the cx arguments")
		return 2, true
	}
	backingName, sandboxDirectory := sandbox.FileSystemBackingName(arguments[1]), arguments[2]
	var sandboxRoot hostpath.SandboxRoot
	if backingName == sandbox.FileSystemBackingOs {
		root, err := hostpath.SandboxRootNew(sandboxDirectory)
		if err != nil {
			fmt.Fprintf(os.Stderr, "cxos: cannot open the sandbox %s: %v\n", sandboxDirectory, err)
			return 2, true
		}
		sandboxRoot = root
	}
	backing, fileError := sandboxfiles.FileSystemOpen(backingName, sandboxRoot)
	if fileError != nil {
		fmt.Fprintf(os.Stderr, "cxos: cannot open the sandbox: %s\n", fileError.FileErrorText)
		return 2, true
	}
	defer func() {
		if err := sandboxfiles.FileSystemClose(backing); err != nil {
			fmt.Fprintln(os.Stderr, "cxos: closing the sandbox:", err)
		}
	}()
	stopContext, stop := context.WithCancel(context.Background())
	defer stop()
	events := childEventWriterNew(os.Stdout, stop)
	watched := fileSystemWatchedNew(backing, events)
	go func() {
		if _, err := io.Copy(io.Discard, os.Stdin); err != nil {
			fmt.Fprintln(os.Stderr, "cxos: reading the stop pipe:", err)
		}
		stop()
	}()
	reportEnd := make(chan struct{})
	reportDone := make(chan struct{})
	go func() {
		defer close(reportDone)
		ticker := time.NewTicker(taskChildCountReportMilliseconds * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				watched.fileSystemWatchedCountsReport()
			case <-reportEnd:
				return
			}
		}
	}()
	code = cx.SourceFilesExecuteFon(arguments[3:], cx.SourceFilesExecuteOptions{
		SourceFilesExecuteOptionsStdoutWriter: childOutputStream{childOutputStreamEvents: events, childOutputStreamKindName: childEventKindStdout},
		SourceFilesExecuteOptionsStderrWriter: childOutputStream{childOutputStreamEvents: events, childOutputStreamKindName: childEventKindStderr},
		SourceFilesExecuteOptionsStopContext:  stopContext,
		SourceFilesExecuteOptionsFileSystem:   watched,
	})
	close(reportEnd)
	<-reportDone
	watched.fileSystemWatchedCountsReport()
	return code, true
}
