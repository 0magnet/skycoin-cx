package cx

import (
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"

	syspackages "github.com/skycoin/skycoin-cx/t0-cx-compiler-built-in-package-names"
	hostpath "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-validated-host-paths"
	digest "github.com/skycoin/skycoin-cx/t0-cx-runtime-hash-blake3-256"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	buildversion "github.com/skycoin/skycoin-cx/t3-cx-terminal-program-cx-version-text"
)

// coresCommand is the first argument of cx that builds the cx build cores
// into the user cache, see "cx cores" in README.md (decision D233).
const coresCommand = "cores"

// coresCacheName is the directory of the cores under the user cache
// directory of cx.
const coresCacheName = "cores"

// coresBuildFlags are the go build flags of a core, the same in cx cores and
// in make release-archives. -buildvcs=false and -mod=readonly make a core
// built in a checkout and one built in the module cache the same bytes.
var coresBuildFlags = []string{"-trimpath", "-buildvcs=false", "-mod=readonly", "-ldflags=-s"}

// coresMissingHint ends the message of cx build when no core is found.
const coresMissingHint = "run cx cores once to build the cores into the user cache (it needs Go), or make build in a checkout, or give one with --core"

// coresSources are the places cx build looks for a core, in order after
// --core. A field that is empty is skipped, and a directory the system
// gives that is not a valid host path is left empty.
type coresSources struct {
	coresSourcesExecutableDirectory hostpath.CxRuntimeExecutableDirectory
	coresSourcesArchive             []byte
	coresSourcesCacheDirectory      hostpath.HostPath
	coresSourcesVersion             buildversion.ModuleVersionText
}

// moduleVersionDevel reports whether version names no source that go can
// download: a build from a checkout, with or without local changes.
func moduleVersionDevel(version buildversion.ModuleVersionText) bool {
	return version == "" || version == "(devel)" || strings.Contains(string(version), "+dirty")
}

// coresCacheKey returns the directory name of the cores of version under the
// cores cache, with the platform, and with suffix when it is not "".
func coresCacheKey(version buildversion.ModuleVersionText, suffix string) string {
	key := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-' {
			return r
		}
		return '_'
	}, string(version)) + "-" + runtime.GOOS + "-" + runtime.GOARCH
	if suffix != "" {
		key += "-" + suffix
	}
	return key
}

// coresCacheDirectory returns the cores cache of the user, which holds one
// directory per coresCacheKey.
func coresCacheDirectory() (hostpath.HostPath, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return hostpath.HostPath{}, err
	}
	return hostpath.HostPathMakeFof(filepath.Join(cache, "cx", coresCacheName))
}

// coresCacheKeyDirectory returns the directory of key in the cores cache.
func coresCacheKeyDirectory(cache hostpath.HostPath, key string) (hostpath.CxRuntimeExecutableDirectory, error) {
	return hostpath.CxRuntimeExecutableDirectoryMakeFof(filepath.Join(cache.HostPathTextReadFof(), key))
}

// buildCorePath returns the core binary to use for a program that enables
// libraries. A --core that names a file is the core, and a directory holds
// the cores by buildCoreFileName. Without --core, cx build looks next to the
// running cx, then in the cores cx carries, then in the cache of cx cores.
func buildCorePath(coreGiven hostpath.HostPath, libraries []syspackages.PackageLibraryName) (hostpath.HostPath, string) {
	if coreGiven.HostPathTextReadFof() != "" {
		return buildCoreGiven(coreGiven, libraries)
	}
	sources := coresSources{coresSourcesArchive: buildCoresArchive(), coresSourcesVersion: buildversion.ModuleVersion()}
	if executable, err := os.Executable(); err == nil {
		if directory, err := hostpath.CxRuntimeExecutableDirectoryMakeFof(filepath.Dir(executable)); err == nil {
			sources.coresSourcesExecutableDirectory = directory
		}
	}
	if cache, err := coresCacheDirectory(); err == nil {
		sources.coresSourcesCacheDirectory = cache
	}
	return buildCoreFind(sources, libraries)
}

// buildCoreGiven returns the core of --core, a core or a directory of cores.
func buildCoreGiven(coreGiven hostpath.HostPath, libraries []syspackages.PackageLibraryName) (hostpath.HostPath, string) {
	if pathStat, err := os.Stat(coreGiven.HostPathTextReadFof()); err != nil || !pathStat.IsDir() {
		return coreGiven, ""
	}
	corePath, err := coreGiven.HostPathToCxRuntimeExecutableDirectoryConvertFof().CxRuntimeExecutableFilePathJoinFof(string(buildCoreFileName(libraries)))
	if err != nil {
		return hostpath.HostPath{}, fmt.Sprintf("the core %s in --core %s: %v", buildCoreFileName(libraries), coreGiven.HostPathTextReadFof(), err)
	}
	if _, err := os.Stat(corePath.HostPathTextReadFof()); err != nil {
		return hostpath.HostPath{}, fmt.Sprintf("no core %s, which links the enabled libraries the program calls, build the cores with make build or give one with --core", corePath.HostPathTextReadFof())
	}
	return corePath, ""
}

// buildCoreFind returns the core that links libraries from sources, or the
// problem.
func buildCoreFind(sources coresSources, libraries []syspackages.PackageLibraryName) (hostpath.HostPath, string) {
	coreFileName := buildCoreFileName(libraries)
	if sources.coresSourcesExecutableDirectory.HostPathTextReadFof() != "" {
		if corePath, err := sources.coresSourcesExecutableDirectory.CxRuntimeExecutableFilePathJoinFof(string(coreFileName)); err == nil {
			if _, err := os.Stat(corePath.HostPathTextReadFof()); err == nil {
				return corePath, ""
			}
		}
	}
	if len(sources.coresSourcesArchive) > 0 {
		if sources.coresSourcesCacheDirectory.HostPathTextReadFof() == "" {
			return hostpath.HostPath{}, fmt.Sprintf("no user cache directory to unpack the core %s that cx carries into, give a core with --core", coreFileName)
		}
		corePath, err := coresArchiveExtract(sources, coreFileName)
		if err != nil {
			return hostpath.HostPath{}, fmt.Sprintf("unpacking the core %s that cx carries: %v", coreFileName, err)
		}
		return corePath, ""
	}
	if sources.coresSourcesCacheDirectory.HostPathTextReadFof() != "" && !moduleVersionDevel(sources.coresSourcesVersion) {
		if directory, err := coresCacheKeyDirectory(sources.coresSourcesCacheDirectory, coresCacheKey(sources.coresSourcesVersion, "")); err == nil {
			if corePath, found := coresCachedVerified(directory, coreFileName, nil); found {
				return corePath, ""
			}
		}
	}
	return hostpath.HostPath{}, fmt.Sprintf("no core %s, which links the enabled libraries the program calls, next to cx or in the user cache, %s", coreFileName, coresMissingHint)
}

// coresCachedVerified returns the core name of directory when its hash is
// the one of hashes, or of the sums file of directory when hashes is nil.
func coresCachedVerified(directory hostpath.CxRuntimeExecutableDirectory, coreFileName cxRuntimeExecutableArchiveFileName, hashes map[cxRuntimeExecutableArchiveFileName]cxRuntimeExecutableArchiveFileHashHexText) (hostpath.HostPath, bool) {
	if hashes == nil {
		sumsPath, err := directory.CxRuntimeExecutableFilePathJoinFof(string(cxRuntimeExecutableSumsFileName))
		if err != nil {
			return hostpath.HostPath{}, false
		}
		sums, err := os.ReadFile(sumsPath.HostPathTextReadFof())
		if err != nil {
			return hostpath.HostPath{}, false
		}
		if hashes, err = cxRuntimeExecutableSumsParse(sums); err != nil {
			return hostpath.HostPath{}, false
		}
	}
	corePath, err := directory.CxRuntimeExecutableFilePathJoinFof(string(coreFileName))
	if err != nil {
		return hostpath.HostPath{}, false
	}
	core, err := os.ReadFile(corePath.HostPathTextReadFof())
	if err != nil || !cxRuntimeExecutableSumMatches(hashes, coreFileName, core) {
		return hostpath.HostPath{}, false
	}
	return corePath, true
}

// coresArchiveExtract returns the core name of the archive cx carries,
// unpacked into the cache under the version and the hash of the archive. A
// cached core that does not match the archive is unpacked again.
func coresArchiveExtract(sources coresSources, coreFileName cxRuntimeExecutableArchiveFileName) (hostpath.HostPath, error) {
	archiveHash := digest.CxHashOfBytes(sources.coresSourcesArchive)
	version := sources.coresSourcesVersion
	if moduleVersionDevel(version) {
		version = "devel"
	}
	directory, err := coresCacheKeyDirectory(sources.coresSourcesCacheDirectory, coresCacheKey(version, hex.EncodeToString(archiveHash[:8])))
	if err != nil {
		return hostpath.HostPath{}, err
	}
	platform, err := cxRuntimeExecutableArchivePlatformReadFof(sources.coresSourcesArchive)
	if err != nil {
		return hostpath.HostPath{}, err
	}
	if platform != PlatformTextOf(PlatformOperatingSystemName(runtime.GOOS), PlatformArchitectureName(runtime.GOARCH)) {
		return hostpath.HostPath{}, fmt.Errorf("cx carries the cores of %s, not of %s, rebuild cx with make build", platform, runtime.GOOS+"/"+runtime.GOARCH)
	}
	hashes, err := cxRuntimeExecutableArchiveFileHashesReadFof(sources.coresSourcesArchive)
	if err != nil {
		return hostpath.HostPath{}, err
	}
	if corePath, found := coresCachedVerified(directory, coreFileName, hashes); found {
		return corePath, nil
	}
	corePath, err := directory.CxRuntimeExecutableFilePathJoinFof(string(coreFileName))
	if err != nil {
		return hostpath.HostPath{}, err
	}
	core, err := cxRuntimeExecutableExtractFof(sources.coresSourcesArchive, coreFileName)
	if err != nil {
		return hostpath.HostPath{}, err
	}
	if err := os.MkdirAll(directory.HostPathTextReadFof(), 0o755); err != nil {
		return hostpath.HostPath{}, err
	}
	// Each cx writes its own file and renames it into place, so parallel
	// builds never run a half written core.
	partial, err := os.CreateTemp(directory.HostPathTextReadFof(), string(coreFileName)+".*.partial")
	if err != nil {
		return hostpath.HostPath{}, err
	}
	_, writeErr := partial.Write(core)
	closeErr := partial.Close()
	if writeErr == nil {
		writeErr = closeErr
	}
	if writeErr == nil {
		writeErr = coresExecutableMark(partial.Name())
	}
	if writeErr == nil {
		writeErr = os.Rename(partial.Name(), corePath.HostPathTextReadFof())
	}
	if writeErr != nil {
		return hostpath.HostPath{}, errors.Join(writeErr, os.Remove(partial.Name()))
	}
	return corePath, nil
}

// coresRun runs cx cores with args, the arguments after "cores", and returns
// the exit code.
func coresRun(cores *cobra.Command, args []string) int {
	var options coresOptions
	flags := coresOptionsFlagSetMake(&options)
	flags.SetOutput(io.Discard)
	err := flags.Parse(args)
	if options.coresOptionsHelp || errors.Is(err, flag.ErrHelp) || len(args) > 0 && args[0] == "help" {
		commandHelpOf(cores)
		return valuetypes.CXSuccess
	}
	if err != nil {
		return coresFail(fmt.Sprintf("%v, see cx cores --help", err))
	}
	if flags.NArg() > 0 {
		return coresFail(fmt.Sprintf("cx cores takes no arguments, not %s, see cx cores --help", flags.Arg(0)))
	}
	if options.coresOptionsArchiveFileText != "" && options.coresOptionsExecutableFolderText != "" {
		return coresArchiveWrite(options)
	}
	if flags.NFlag() > 0 {
		return coresFail(fmt.Sprintf("writing an archive needs --%s and --%s, see cx cores --help", coresFlagArchiveWrite, coresFlagRuntimeExecutableFolder))
	}
	if len(buildCoresArchive()) > 0 {
		fmt.Println("cx cores: this cx carries its cores, cx build unpacks them, nothing to do")
		return valuetypes.CXSuccess
	}
	version := buildversion.ModuleVersion()
	if moduleVersionDevel(version) {
		return coresFail(fmt.Sprintf("this cx was built from a checkout (version %q), which go cannot download, run make build in the checkout, which puts the cores next to cx", version))
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		return coresFail("cx cores builds the cores with Go, and there is no go on PATH, install Go or use a release cx, which carries its cores")
	}
	cache, err := coresCacheDirectory()
	if err != nil {
		return coresFail(fmt.Sprintf("no user cache directory for the cores: %v", err))
	}
	directory, err := coresBuild(goTool, version, cache)
	if err != nil {
		return coresFail(err.Error())
	}
	fmt.Printf("cx cores: %d cores of %s %s in %s\n", len(cxRuntimeExecutableLibrarySets), buildversion.ModulePath, version, directory.HostPathTextReadFof())
	return valuetypes.CXSuccess
}

// coresBuild builds every core of version with goTool from the source in the
// module cache, into the cores cache under cache, and returns the directory.
func coresBuild(goTool string, version buildversion.ModuleVersionText, cache hostpath.HostPath) (directory hostpath.CxRuntimeExecutableDirectory, err error) {
	directory, err = coresCacheKeyDirectory(cache, coresCacheKey(version, ""))
	if err != nil {
		return hostpath.CxRuntimeExecutableDirectory{}, err
	}
	if err := os.MkdirAll(cache.HostPathTextReadFof(), 0o755); err != nil {
		return hostpath.CxRuntimeExecutableDirectory{}, err
	}
	scratch, err := os.MkdirTemp(cache.HostPathTextReadFof(), "build-*")
	if err != nil {
		return hostpath.CxRuntimeExecutableDirectory{}, err
	}
	// After the rename into place there is nothing left to remove.
	defer func() { err = errors.Join(err, os.RemoveAll(scratch)) }()
	environment := append(os.Environ(), "GOWORK=off", "GOFLAGS=", "CGO_ENABLED=0", "GOOS="+runtime.GOOS, "GOARCH="+runtime.GOARCH)

	fmt.Fprintf(os.Stderr, "cx cores: go mod download %s@%s\n", buildversion.ModulePath, version)
	download := exec.Command(goTool, "mod", "download", buildversion.ModulePath+"@"+string(version))
	download.Dir, download.Env, download.Stdout, download.Stderr = scratch, environment, os.Stderr, os.Stderr
	if err := download.Run(); err != nil {
		return hostpath.CxRuntimeExecutableDirectory{}, fmt.Errorf("go mod download %s@%s: %v", buildversion.ModulePath, version, err)
	}
	// encoding/json is not used outside the t0 tools (skycoin-cx#509), so the
	// module directory comes from go list instead of go mod download -json.
	list := exec.Command(goTool, "list", "-m", "-f", "{{.Dir}}", buildversion.ModulePath+"@"+string(version))
	list.Dir, list.Env, list.Stderr = scratch, environment, os.Stderr
	listed, err := list.Output()
	moduleDirectory := strings.TrimSpace(string(listed))
	if err != nil || moduleDirectory == "" {
		return hostpath.CxRuntimeExecutableDirectory{}, fmt.Errorf("go list -m %s@%s gave no module directory: %v", buildversion.ModulePath, version, err)
	}

	cores := map[cxRuntimeExecutableArchiveFileName][]byte{}
	for _, libraries := range cxRuntimeExecutableLibrarySets {
		coreFileName := buildCoreFileName(libraries)
		tags := append([]string{"netgo", "osusergo", "cxcore"}, cxRuntimeExecutableBuildTagsOfLibraries(libraries)...)
		if valuetypes.PointerSizeBytes == 8 {
			tags = append(tags, "ptr64")
		}
		arguments := append(append([]string{"build"}, coresBuildFlags...), "-tags="+strings.Join(tags, " "), "-o", filepath.Join(scratch, string(coreFileName)), "./t3-cx-terminal-program-serialized-program-runner")
		fmt.Fprintf(os.Stderr, "cx cores: go %s\n", strings.Join(arguments, " "))
		build := exec.Command(goTool, arguments...)
		build.Dir, build.Env, build.Stdout, build.Stderr = moduleDirectory, environment, os.Stderr, os.Stderr
		if err := build.Run(); err != nil {
			return hostpath.CxRuntimeExecutableDirectory{}, fmt.Errorf("building the core %s: %v", coreFileName, err)
		}
		core, err := os.ReadFile(filepath.Join(scratch, string(coreFileName)))
		if err != nil {
			return hostpath.CxRuntimeExecutableDirectory{}, err
		}
		cores[coreFileName] = core
	}
	if err := os.WriteFile(filepath.Join(scratch, string(cxRuntimeExecutableSumsFileName)), cxRuntimeExecutableSumsFormat(cores), 0o644); err != nil {
		return hostpath.CxRuntimeExecutableDirectory{}, err
	}
	if err := os.RemoveAll(directory.HostPathTextReadFof()); err != nil {
		return hostpath.CxRuntimeExecutableDirectory{}, err
	}
	if err := os.Rename(scratch, directory.HostPathTextReadFof()); err != nil {
		return hostpath.CxRuntimeExecutableDirectory{}, err
	}
	return directory, nil
}

func coresFail(failureText string) int {
	fmt.Fprintf(os.Stderr, "cx cores: %s\n", failureText)
	return valuetypes.CXCompilationError
}

// commandCores returns cx cores, which takes flags and no arguments.
func commandCores() *cobra.Command {
	command := &cobra.Command{
		Use:   coresCommand + " [--" + coresFlagArchiveWrite + " file --" + coresFlagRuntimeExecutableFolder + " folder]",
		Short: "Build the cx build cores into the user cache, for a cx from go install",
		Long: `Builds the cx build cores, ` + buildCoreName + ` and one per set of system libraries,
for this platform into the user cache, where cx build finds them. A cx
installed with go install github.com/skycoin/skycoin-cx@latest carries no
cores and needs this once per version. It runs go mod download for the
version of cx, from its build information, and go build of each core in the
module cache, with the flags of the release, so the cores are the ones a
release cx carries. It needs Go on PATH. A release cx, or cx from make
build, needs no cx cores.

With --` + coresFlagArchiveWrite + ` it writes cores that are built already as one
archive instead. make build and make release-archives do so with a cx that
carries no cores, and then build the cx that carries them.`,
		DisableFlagParsing:    true,
		DisableFlagsInUseLine: true,
		Run:                   commandExitRun(coresRun),
	}
	command.Flags().AddFlagSet(commandFlagsFromGo(coresOptionsFlagSetMake(&coresOptions{}), map[string]string{"help": "h"}))
	return command
}

// coresExecutableMark makes the core at path executable, as go build leaves
// it.
func coresExecutableMark(path string) error {
	core, err := os.Open(path)
	if err != nil {
		return err
	}
	return errors.Join(core.Chmod(0o755), core.Close())
}
