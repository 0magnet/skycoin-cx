package cx

import (
	"fmt"
	"os"

	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-hostpath"
	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	cxabihostllmserver "github.com/skycoin/skycoin-cx/t2-cx-host-cxabihostllmserver"
	cxabihostoperatingsystem "github.com/skycoin/skycoin-cx/t2-cx-host-cxabihostoperatingsystem"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	cxabihostanswerfile "github.com/skycoin/skycoin-cx/t3-cx-library-cxabihostanswerfile"
)

// hostAbiRecordStart gives prgrm commandHost, nil for a live host, and its host of
// the LLM with decodeExecutor, nil for none, and records or replays its commands by
// --host-abi-record and --host-abi-replay. end follows the run and returns what
// went wrong. problem is why the run cannot start.
func hostAbiRecordStart(prgrm *ast.CXProgram, options cxCmdFlags, commandHost cxabi.CxAbiHost, decodeExecutor cxabi.CxAbiLlmDecodeExecutor) (end func() string, problem string) {
	flagName, recordPathText := "--host-abi-record", options.hostAbiRecord
	switch {
	case options.hostAbiRecord != "" && options.hostAbiReplay != "":
		return nil, "--host-abi-record and --host-abi-replay cannot both be given"
	case options.hostAbiReplay != "":
		flagName, recordPathText = "--host-abi-replay", options.hostAbiReplay
	case options.hostAbiRecord == "":
		prgrm.ProgramCxAbiHost = commandHost
		if prgrm.ProgramLibrariesUsed[opcodetable.LibraryCodeLlmContext] || prgrm.ProgramLibrariesUsed[opcodetable.LibraryCodeLlmAsynchronous] {
			prgrm.ProgramCxAbiHost = cxabihostllmserver.CxAbiHostLlmServerMakeFof(hostAbiCommandHostOf(prgrm, commandHost), decodeExecutor)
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
	host := cxabihostanswerfile.CxAbiHostAnswerFileWriterMakeFof(cxabihostllmserver.CxAbiHostLlmServerMakeFof(hostAbiCommandHostOf(prgrm, commandHost), decodeExecutor), file)
	prgrm.ProgramCxAbiHost = host
	return func() string {
		err := host.CxAbiHostAnswerFileWriterEndWriteFon()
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
func hostAbiCommandHostOf(prgrm *ast.CXProgram, commandHost cxabi.CxAbiHost) cxabi.CxAbiHost {
	if commandHost == nil {
		return cxabihostoperatingsystem.CxAbiHostOperatingSystemMakeFof(prgrm.ProgramHostProviderOf, nil)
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
	host, err := cxabihostanswerfile.CxAbiHostAnswerFileReaderMakeFof(cxabihostoperatingsystem.CxAbiHostOperatingSystemMakeFof(nil, nil), record)
	if err != nil {
		return nil, fmt.Sprintf("%s: %s: %v", flagName, recordPath.Text(), err)
	}
	prgrm.ProgramCxAbiHost = host
	return func() string {
		if err := host.CxAbiHostAnswerFileReaderDifferenceReadFof(); err != nil {
			return fmt.Sprintf("%s: %v", flagName, err)
		}
		return ""
	}, ""
}
