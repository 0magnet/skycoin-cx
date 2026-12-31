package cx

import (
	"fmt"
	"os"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	hostpath "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-validated-host-paths"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	cxabihostoperatingsystem "github.com/skycoin/skycoin-cx/t2-cx-operating-system-access-abi-command-executor"
	cxabihostcommandoutputfile "github.com/skycoin/skycoin-cx/t2-cx-operating-system-access-abi-command-output-replay-file"
)

// cxAbiHostCommandOutputFileStart gives prgrm commandHost, nil for a live host, and its host of
// the LLM with decodeExecutor, nil for none, and writes or replays its command outputs by
// --host-abi-record and --host-abi-replay. open comes right before the program starts, so a
// refused program leaves no file, and end follows its run. Both return what went wrong.
func cxAbiHostCommandOutputFileStart(prgrm *ast.CXProgram, options cxCmdFlags, commandHost cxabi.CxAbiHost, decodeExecutor cxabi.CxAbiLlmDecodeExecutor) (open func() string, end func() string, problem string) {
	flagName, outputFilePathText := "--host-abi-record", options.hostAbiRecord
	switch {
	case options.hostAbiRecord != "" && options.hostAbiReplay != "":
		return nil, nil, "--host-abi-record and --host-abi-replay cannot both be given"
	case options.hostAbiReplay != "":
		flagName, outputFilePathText = "--host-abi-replay", options.hostAbiReplay
	case options.hostAbiRecord == "":
		prgrm.ProgramRun.CxIrRunCxAbiHost = commandHost
		if prgrm.ProgramLibrariesUsed[opcodetable.LibraryCodeLlmContext] || prgrm.ProgramLibrariesUsed[opcodetable.LibraryCodeLlmAsynchronous] {
			prgrm.ProgramRun.CxIrRunCxAbiHost = cxAbiHostLlmServerMakeFof(hostAbiCommandHostOf(prgrm, commandHost), decodeExecutor)
		}
		return cxAbiHostCommandOutputFileOpenNone, cxAbiHostCommandOutputFileOpenNone, ""
	}
	outputFilePath, err := hostpath.HostPathFileMakeFof(outputFilePathText)
	if err != nil {
		return nil, nil, fmt.Sprintf("%s: %v", flagName, err)
	}
	if options.hostAbiReplay != "" {
		end, problem = cxAbiHostCommandOutputFileReadStart(prgrm, flagName, outputFilePath)
		return cxAbiHostCommandOutputFileOpenNone, end, problem
	}
	// The writer writes nothing before the first command of the program.
	file := &cxAbiHostCommandOutputFileOpenedLater{}
	host := cxabihostcommandoutputfile.CxAbiHostCommandOutputFileWriterMakeFof(cxAbiHostLlmServerMakeFof(hostAbiCommandHostOf(prgrm, commandHost), decodeExecutor), file)
	prgrm.ProgramRun.CxIrRunCxAbiHost = host
	open = func() string {
		var err error
		if file.File, err = os.OpenFile(outputFilePath.HostPathTextReadFof(), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600); err != nil {
			return fmt.Sprintf("%s: %v", flagName, err)
		}
		return ""
	}
	end = func() string {
		err := host.CxAbiHostCommandOutputFileWriterEndWriteFon()
		if closeError := file.Close(); err == nil {
			err = closeError
		}
		if err != nil {
			return fmt.Sprintf("%s: %v", flagName, err)
		}
		return ""
	}
	return open, end, ""
}

// cxAbiHostCommandOutputFileOpenedLater is the output file of --host-abi-record, nil until the
// program starts.
type cxAbiHostCommandOutputFileOpenedLater struct {
	*os.File
}

func cxAbiHostCommandOutputFileOpenNone() string { return "" }

// hostAbiCommandHostOf returns commandHost, or a live host for prgrm without one.
func hostAbiCommandHostOf(prgrm *ast.CXProgram, commandHost cxabi.CxAbiHost) cxabi.CxAbiHost {
	if commandHost == nil {
		return cxabihostoperatingsystem.CxAbiHostOperatingSystemMakeFof(prgrm.ProgramHostProviderOf, prgrm.ProgramStandardInputReaderOf, nil)
	}
	return commandHost
}

// cxAbiHostCommandOutputFileReadStart gives prgrm the outputs of the output file at outputFilePath. Its live host
// has no files, so the replay cannot reach one.
func cxAbiHostCommandOutputFileReadStart(prgrm *ast.CXProgram, flagName string, outputFilePath hostpath.HostPathFile) (end func() string, problem string) {
	outputFile, err := os.ReadFile(outputFilePath.HostPathTextReadFof())
	if err != nil {
		return nil, fmt.Sprintf("%s: %v", flagName, err)
	}
	host, err := cxabihostcommandoutputfile.CxAbiHostCommandOutputFileReaderMakeFof(cxabihostoperatingsystem.CxAbiHostOperatingSystemMakeFof(nil, nil, nil), outputFile)
	if err != nil {
		return nil, fmt.Sprintf("%s: %s: %v", flagName, outputFilePath.HostPathTextReadFof(), err)
	}
	prgrm.ProgramRun.CxIrRunCxAbiHost = host
	return func() string {
		if err := host.CxAbiHostCommandOutputFileReaderDifferenceReadFof(); err != nil {
			return fmt.Sprintf("%s: %v", flagName, err)
		}
		return ""
	}, ""
}
