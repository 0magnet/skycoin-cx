package hostpath

// OutputDirectory is a directory a tool writes a tree of files into. It is
// joined only with a HostPathElementName. The zero value is no directory.
type OutputDirectory struct {
	parts pathBaseRelative
}

// OutputDirectoryNew validates directoryText as a host path. An absolute
// directory outside every project base is a system base of its own.
func OutputDirectoryNew(directoryText string) (OutputDirectory, error) {
	parts, refusal := pathDirectorySplit(directoryText, HostPathBaseDirectoryTypeCodeSystem)
	if refusal != nil {
		return OutputDirectory{}, refusal
	}
	return OutputDirectory{parts: parts}, nil
}

// HostPathTextReadFof returns the directory as given.
func (directory OutputDirectory) HostPathTextReadFof() string {
	return directory.parts.text()
}

// SourceDirectoryJoin returns the src directory below directory.
func (directory OutputDirectory) SourceDirectoryJoin() (OutputDirectory, error) {
	return directory.childDirectoryJoin(sourceDirectoryElementText)
}

// ChildDirectoryJoin returns the directory element below directory.
func (directory OutputDirectory) ChildDirectoryJoin(element HostPathElementName) (OutputDirectory, error) {
	return directory.childDirectoryJoin(element.elementText)
}

func (directory OutputDirectory) childDirectoryJoin(elementText string) (OutputDirectory, error) {
	parts, refusal := directory.parts.childJoin(elementText)
	if refusal != nil {
		return OutputDirectory{}, refusal
	}
	return OutputDirectory{parts: parts}, nil
}

// ChildFileJoin returns the file element in directory.
func (directory OutputDirectory) ChildFileJoin(element HostPathElementName) (HostPath, error) {
	parts, refusal := directory.parts.childJoin(element.elementText)
	if refusal != nil {
		return HostPath{}, refusal
	}
	return HostPath{parts: parts}, nil
}
