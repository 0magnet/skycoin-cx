package hostpath

// CxBuildOutputFile is the file cx build writes, a program appended to a core,
// an image or an LLVM module or executable.
type CxBuildOutputFile struct {
	parts pathBaseRelative
}

// CxBuildOutputFileMakeFof validates pathText as a host path that names a file.
func CxBuildOutputFileMakeFof(pathText string) (CxBuildOutputFile, error) {
	parts, refusal := filePathSplit(pathText)
	if refusal != nil {
		return CxBuildOutputFile{}, refusal
	}
	return CxBuildOutputFile{parts: parts}, nil
}

// HostPathTextReadFof returns the path as given.
func (builtProgramFile CxBuildOutputFile) HostPathTextReadFof() string {
	return builtProgramFile.parts.text()
}
