package hostpath

// HostPathBaseDirectoryGid is the index of a base directory in the base table of the
// process, see docs/HostPaths.md. It never leaves the process, so it is not
// a tagged CX handle of docs/GidVariants.md.
type HostPathBaseDirectoryGid int32

// HostPathBaseDirectoryGidWorkingDirectory is the base of a relative path, the working
// directory the OS resolves it against. Its relative part is the whole path.
const HostPathBaseDirectoryGidWorkingDirectory HostPathBaseDirectoryGid = 0
