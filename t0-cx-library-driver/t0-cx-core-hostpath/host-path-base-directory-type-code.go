package hostpath

// HostPathBaseDirectoryTypeCode says whether an absolute path below a base is split at it.
type HostPathBaseDirectoryTypeCode uint8

const (
	// HostPathBaseDirectoryTypeCodeProject is a project or working folder. An absolute path below
	// it is split there, so the part below it is checked.
	HostPathBaseDirectoryTypeCodeProject HostPathBaseDirectoryTypeCode = iota + 1
	// HostPathBaseDirectoryTypeCodeSystem is a directory the system gives, such as TMPDIR or the
	// user cache. Only a path joined to it by its Gid is below it.
	HostPathBaseDirectoryTypeCodeSystem
)
