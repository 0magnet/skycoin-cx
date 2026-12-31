package filelog

import (
	"fmt"
	"strconv"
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
		return nil, fmt.Errorf("%w: unknown operation kind %d", FileLogOperationInvalidError, int(kind))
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
	return fmt.Errorf("%w: unknown operation kind %q", FileLogOperationInvalidError, text)
}
