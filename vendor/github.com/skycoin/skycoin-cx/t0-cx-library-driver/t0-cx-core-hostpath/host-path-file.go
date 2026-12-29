package hostpath

// HostPathFile is a host path that names a file, for a host that reads or
// writes a file its user names and has no type of its own for it.
type HostPathFile struct {
	parts pathBaseRelative
}

// HostPathFileMakeFof validates pathText as a host path that names a file.
func HostPathFileMakeFof(pathText string) (HostPathFile, error) {
	parts, refusal := filePathSplit(pathText)
	if refusal != nil {
		return HostPathFile{}, refusal
	}
	return HostPathFile{parts: parts}, nil
}

// HostPathTextReadFof returns the path as given, or "" for the zero value, a flag not given.
func (pathFile HostPathFile) HostPathTextReadFof() string {
	return pathFile.parts.text()
}
