package cxabihostanswerfile

// cxAbiHostAnswerFileError is why a record cannot be replayed or how a run differs from it.
type cxAbiHostAnswerFileError string

func (cxAbiHostAnswerFileErrorText cxAbiHostAnswerFileError) Error() string {
	return string(cxAbiHostAnswerFileErrorText)
}
