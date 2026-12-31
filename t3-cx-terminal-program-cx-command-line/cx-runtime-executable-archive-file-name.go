package cx

// cxRuntimeExecutableArchiveFileName is the file name of an archive entry, a core, the sums file
// or the platform file, and of the same file beside the cores on disk.
type cxRuntimeExecutableArchiveFileName string

// cxRuntimeExecutableFileNamePrefix starts the file name of every core, see cxRuntimeExecutableFileNameOfLibraries.
const cxRuntimeExecutableFileNamePrefix cxRuntimeExecutableArchiveFileName = "cx-core"

// cxRuntimeExecutableSumsFileName is the first entry of an archive and the file beside the
// cores that cx cores builds: one line per core, its BLAKE3-256 in hex, two
// spaces and its file name.
const cxRuntimeExecutableSumsFileName cxRuntimeExecutableArchiveFileName = "cx-core.sums"

// cxRuntimeExecutableArchivePlatformFileName is the first entry of an archive, the GOOS and GOARCH of
// its cores as goos/goarch.
const cxRuntimeExecutableArchivePlatformFileName cxRuntimeExecutableArchiveFileName = "cx-core.platform"
