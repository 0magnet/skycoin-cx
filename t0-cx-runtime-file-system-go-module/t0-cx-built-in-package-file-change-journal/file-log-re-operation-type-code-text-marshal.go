package filelog

import (
	"fmt"
	"strconv"
)

// String returns the kind's JSON name, or its number when it has none.
func (kind FileLogReOperationTypeCode) String() string {
	if text, found := fileLogReOperationTypeCodeTexts[kind]; found {
		return text
	}
	return "FileLogReOperationTypeCode(" + strconv.Itoa(int(kind)) + ")"
}

// MarshalText writes the kind's JSON name.
func (kind FileLogReOperationTypeCode) MarshalText() ([]byte, error) {
	text, found := fileLogReOperationTypeCodeTexts[kind]
	if !found {
		return nil, fmt.Errorf("%w: unknown operation kind %d", FileLogOperationInvalidError, int(kind))
	}
	return []byte(text), nil
}

// UnmarshalText reads a kind from its JSON name.
func (kind *FileLogReOperationTypeCode) UnmarshalText(text []byte) error {
	for candidate, candidateText := range fileLogReOperationTypeCodeTexts {
		if candidateText == string(text) {
			*kind = candidate
			return nil
		}
	}
	return fmt.Errorf("%w: unknown operation kind %q", FileLogOperationInvalidError, text)
}
