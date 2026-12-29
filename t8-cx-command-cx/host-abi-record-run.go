package cx

import (
	"fmt"
	"os"

	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-hostpath"
	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	hostabilive "github.com/skycoin/skycoin-cx/t2-cx-host-hostabilive"
	hostabillm "github.com/skycoin/skycoin-cx/t2-cx-host-hostabillm"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	hostabirecord "github.com/skycoin/skycoin-cx/t3-cx-library-hostabirecord"
)

// hostAbiRecordStart gives prgrm commandHost, nil for a live host, and its host of
// the LLM with decodeExecutor, nil for none, and records or replays its commands by
// --host-abi-record and --host-abi-replay. end follows the run and returns what
// went wrong. problem is why the run cannot start.
func hostAbiRecordStart(prgrm *ast.CXProgram, options cxCmdFlags, commandHost hostabi.CommandHost, decodeExecutor hostabi.LlmDecodeExecutor) (end func() string, problem string) {
	flagName, recordPathText := "--host-abi-record", options.hostAbiRecord
	switch {
	case options.hostAbiRecord != "" && options.hostAbiReplay != "":
		return nil, "--host-abi-record and --host-abi-replay cannot both be given"
	case options.hostAbiReplay != "":
		flagName, recordPathText = "--host-abi-replay", options.hostAbiReplay
	case options.hostAbiRecord == "":
		prgrm.ProgramHostAbiHost = commandHost
		if prgrm.ProgramLibrariesUsed[opcodetable.LibraryCodeLlmContext] || prgrm.ProgramLibrariesUsed[opcodetable.LibraryCodeLlmAsynchronous] {
			prgrm.ProgramHostAbiHost = hostabillm.LlmHostMake(hostAbiCommandHostOf(prgrm, commandHost), decodeExecutor)
		}
		return func() string { return "" }, ""
	}
	recordPath, err := hostpath.PathFileNew(recordPathText)
	if err != nil {
		return nil, fmt.Sprintf("%s: %v", flagName, err)
	}
	if options.hostAbiReplay != "" {
		return hostAbiReplayStart(prgrm, flagName, recordPath)
	}
	file, err := os.OpenFile(recordPath.Text(), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, fmt.Sprintf("%s: %v", flagName, err)
	}
	host := hostabirecord.RecordHostMake(hostabillm.LlmHostMake(hostAbiCommandHostOf(prgrm, commandHost), decodeExecutor), file)
	prgrm.ProgramHostAbiHost = host
	return func() string {
		err := host.RecordHostEnd()
		if closeError := file.Close(); err == nil {
			err = closeError
		}
		if err != nil {
			return fmt.Sprintf("%s: %v", flagName, err)
		}
		return ""
	}, ""
}

// hostAbiCommandHostOf returns commandHost, or a live host for prgrm without one.
func hostAbiCommandHostOf(prgrm *ast.CXProgram, commandHost hostabi.CommandHost) hostabi.CommandHost {
	if commandHost == nil {
		return hostabilive.LiveHostMake(prgrm.ProgramHostProviderOf, nil)
	}
	return commandHost
}

// hostAbiReplayStart answers prgrm from the record at recordPath. Its live host
// has no files, so the replay cannot reach one.
func hostAbiReplayStart(prgrm *ast.CXProgram, flagName string, recordPath hostpath.PathFile) (end func() string, problem string) {
	record, err := os.ReadFile(recordPath.Text())
	if err != nil {
		return nil, fmt.Sprintf("%s: %v", flagName, err)
	}
	host, err := hostabirecord.ReplayHostMake(hostabilive.LiveHostMake(nil, nil), record)
	if err != nil {
		return nil, fmt.Sprintf("%s: %s: %v", flagName, recordPath.Text(), err)
	}
	prgrm.ProgramHostAbiHost = host
	return func() string {
		if err := host.ReplayHostEnd(); err != nil {
			return fmt.Sprintf("%s: %v", flagName, err)
		}
		return ""
	}, ""
}
