package hostpath

// NetCommandOutputFile is the replay record of the net library that a run
// writes with --net-record or reads with --net-replay or CX_NET_REPLAY.
type NetCommandOutputFile struct {
	parts pathBaseRelative
}

// NetCommandOutputFileMakeFof validates pathText as a host path that names a file.
func NetCommandOutputFileMakeFof(pathText string) (NetCommandOutputFile, error) {
	parts, refusal := filePathSplit(pathText)
	if refusal != nil {
		return NetCommandOutputFile{}, refusal
	}
	return NetCommandOutputFile{parts: parts}, nil
}

// HostPathTextReadFof returns the path as given.
func (recordFile NetCommandOutputFile) HostPathTextReadFof() string {
	return recordFile.parts.text()
}
