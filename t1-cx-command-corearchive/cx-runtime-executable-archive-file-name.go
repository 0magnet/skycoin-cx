package corearchive

// CxRuntimeExecutableArchiveFileName is the file name of an archive entry, a core, the sums file
// or the platform file, and of the same file beside the cores on disk.
type CxRuntimeExecutableArchiveFileName string

// CxRuntimeExecutableFileNamePrefix starts the file name of every core, see FileName.
const CxRuntimeExecutableFileNamePrefix CxRuntimeExecutableArchiveFileName = "cx-core"

// SumsFileName is the first entry of an archive and the file beside the
// cores that cx cores builds: one line per core, its BLAKE3-256 in hex, two
// spaces and its file name.
const SumsFileName CxRuntimeExecutableArchiveFileName = "cx-core.sums"

// PlatformFileName is the first entry of an archive, the GOOS and GOARCH of
// its cores as goos/goarch.
const PlatformFileName CxRuntimeExecutableArchiveFileName = "cx-core.platform"
