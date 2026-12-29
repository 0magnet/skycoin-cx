package filelogun

import (
	"fmt"
	"strconv"

	filelogdriver "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filelogdriver"
)

// String returns the kind's JSON name, or its number when it has none.
func (kind FileLogUnOperationTypeCode) String() string {
	if text, found := fileLogUnOperationTypeCodeTexts[kind]; found {
		return text
	}
	return "FileLogUnOperationTypeCode(" + strconv.Itoa(int(kind)) + ")"
}

// MarshalText writes the kind's JSON name.
func (kind FileLogUnOperationTypeCode) MarshalText() ([]byte, error) {
	text, found := fileLogUnOperationTypeCodeTexts[kind]
	if !found {
		return nil, fmt.Errorf("%w: unknown operation kind %d", filelogdriver.FileLogOperationInvalidError, int(kind))
	}
	return []byte(text), nil
}

// UnmarshalText reads a kind from its JSON name.
func (kind *FileLogUnOperationTypeCode) UnmarshalText(text []byte) error {
	for candidate, candidateText := range fileLogUnOperationTypeCodeTexts {
		if candidateText == string(text) {
			*kind = candidate
			return nil
		}
	}
	return fmt.Errorf("%w: unknown operation kind %q", filelogdriver.FileLogOperationInvalidError, text)
}
