package cx

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"runtime"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-hostpath"
	"github.com/skycoin/skycoin-cx/t1-cx-command-corearchive"
)

// The flags of cx cores.
const (
	coresFlagArchiveWrite            = "archive-write"
	coresFlagRuntimeExecutableFolder = "runtime-executable-folder"
	coresFlagOperatingSystem         = "platform-operating-system"
	coresFlagArchitecture            = "platform-architecture"
)

// coresOptions holds the flags of cx cores. The last three are for
// coresOptionsArchiveFileText, which is empty when no archive is written.
type coresOptions struct {
	coresOptionsHelp                 bool
	coresOptionsArchiveFileText      string
	coresOptionsExecutableFolderText string
	coresOptionsOperatingSystemText  string
	coresOptionsArchitectureText     string
}

// coresOptionsFlagSetMake returns the flags of cx cores, which parse into
// options.
func coresOptionsFlagSetMake(options *coresOptions) *flag.FlagSet {
	flags := flag.NewFlagSet(coresCommand, flag.ContinueOnError)
	flags.BoolVar(&options.coresOptionsHelp, "help", false, "Print this help")
	flags.StringVar(&options.coresOptionsArchiveFileText, coresFlagArchiveWrite, "", "Build no cores. Write the cores of --"+coresFlagRuntimeExecutableFolder+" as one archive into `file`, which make build and make release-archives embed into cx.")
	flags.StringVar(&options.coresOptionsExecutableFolderText, coresFlagRuntimeExecutableFolder, "", "With --"+coresFlagArchiveWrite+", the `folder` that holds a core for every set of system libraries.")
	flags.StringVar(&options.coresOptionsOperatingSystemText, coresFlagOperatingSystem, runtime.GOOS, "With --"+coresFlagArchiveWrite+", the `GOOS` of the cores. The cores of windows end in .exe.")
	flags.StringVar(&options.coresOptionsArchitectureText, coresFlagArchitecture, runtime.GOARCH, "With --"+coresFlagArchiveWrite+", the `GOARCH` of the cores.")
	return flags
}

// coresArchiveWrite writes the archive of the cores that options name and
// returns the exit code.
func coresArchiveWrite(options coresOptions) int {
	archivePath, err := hostpath.HostPathMakeFof(options.coresOptionsArchiveFileText)
	if err != nil {
		return coresFail(fmt.Sprintf("--%s: %v", coresFlagArchiveWrite, err))
	}
	folder, err := hostpath.CxRuntimeExecutableDirectoryMakeFof(options.coresOptionsExecutableFolderText)
	if err != nil {
		return coresFail(fmt.Sprintf("--%s: %v", coresFlagRuntimeExecutableFolder, err))
	}
	var archive bytes.Buffer
	if err := corearchive.CxRuntimeExecutableArchiveWriteFon(&archive, folder, corearchive.PlatformOperatingSystemName(options.coresOptionsOperatingSystemText), corearchive.PlatformArchitectureName(options.coresOptionsArchitectureText)); err != nil {
		return coresFail(err.Error())
	}
	if err := os.WriteFile(archivePath.HostPathTextReadFof(), archive.Bytes(), 0o644); err != nil {
		return coresFail(err.Error())
	}
	return valuetypes.CXSuccess
}
