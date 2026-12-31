package hostpath

// ProfileFileHostPathReadFof is a host path that is not empty and whose part below its base holds
// only printable ASCII and is at most HostPathLengthMaximum bytes. The zero value
// is no path.
type HostPath struct {
	parts pathBaseRelative
}

// HostPathMakeFof validates pathText as a host path.
func HostPathMakeFof(pathText string) (HostPath, error) {
	parts, refusal := pathFileSplit(pathText)
	if refusal != nil {
		return HostPath{}, refusal
	}
	return HostPath{parts: parts}, nil
}

// HostPathTextReadFof returns the path as given, for the os and filepath calls.
func (path HostPath) HostPathTextReadFof() string {
	return path.parts.text()
}
