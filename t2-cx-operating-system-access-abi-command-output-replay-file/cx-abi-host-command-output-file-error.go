package cxabihostcommandoutputfile

// cxAbiHostCommandOutputFileError is why an output file cannot be replayed or how a run differs from it.
type cxAbiHostCommandOutputFileError string

func (cxAbiHostCommandOutputFileErrorText cxAbiHostCommandOutputFileError) Error() string {
	return string(cxAbiHostCommandOutputFileErrorText)
}
