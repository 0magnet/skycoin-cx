package hostpath

import "path/filepath"

// HostPathToCxRuntimeExecutableDirectoryConvertFof is a directory that holds cx build cores by their file name,
// such as the directory cx cores --archive-write packs. The zero value is no
// directory.
type CxRuntimeExecutableDirectory struct {
	parts pathBaseRelative
}

// CxRuntimeExecutableDirectoryMakeFof validates directoryText as a host path. An absolute
// directory outside every project base is a system base of its own.
func CxRuntimeExecutableDirectoryMakeFof(directoryText string) (CxRuntimeExecutableDirectory, error) {
	parts, refusal := pathDirectorySplit(directoryText, HostPathBaseDirectoryTypeCodeSystem)
	if refusal != nil {
		return CxRuntimeExecutableDirectory{}, refusal
	}
	return CxRuntimeExecutableDirectory{parts: parts}, nil
}

// HostPathTextReadFof returns the directory as given.
func (directory CxRuntimeExecutableDirectory) HostPathTextReadFof() string {
	return directory.parts.text()
}

// CxRuntimeExecutableFilePathJoinFof returns the core coreFileNameText in directory.
func (directory CxRuntimeExecutableDirectory) CxRuntimeExecutableFilePathJoinFof(coreFileNameText string) (HostPath, error) {
	parts, refusal := directory.parts.childJoin(coreFileNameText)
	if refusal != nil {
		return HostPath{}, refusal
	}
	return HostPath{parts: parts}, nil
}

// HostPathToCxRuntimeExecutableDirectoryConvertFof returns the path as a core directory, which has the same
// rules, for a --core that names a directory.
func (path HostPath) HostPathToCxRuntimeExecutableDirectoryConvertFof() CxRuntimeExecutableDirectory {
	return CxRuntimeExecutableDirectory(path)
}

// childJoin returns elementText below parts as filepath.Join gives it, on
// the base of parts when the joined path is still below that base.
func (parts pathBaseRelative) childJoin(elementText string) (pathBaseRelative, *HostPathRefusal) {
	joinedText := filepath.Join(parts.text(), elementText)
	if parts.baseGid != HostPathBaseDirectoryGidWorkingDirectory {
		baseText := baseTextOf(parts.baseGid)
		if baseHolds(baseText, joinedText) {
			return pathBaseRelative{baseGid: parts.baseGid, relativeText: joinedText[len(baseText):]}, pathRelativeCheck(joinedText, len(baseText))
		}
	}
	return pathFileSplit(joinedText)
}
