package hostpath

import (
	"path/filepath"
	"strings"
)

// HostPathElementName is one name of a path, read from stored data and written
// to disk. It is not ".", "..", absolute or a volume, and holds no separator,
// so stored data cannot write outside the directory it is joined to.
type HostPathElementName struct {
	elementText string
}

// HostPathElementNameMakeFof validates elementText as one path element.
func HostPathElementNameMakeFof(elementText string) (HostPathElementName, error) {
	if elementText == "" {
		return HostPathElementName{}, &HostPathRefusal{HostPathRefusalCode: HostPathRefusalCodeElementUnsafe, pathText: elementText}
	}
	if refusal := pathTextCheck(elementText); refusal != nil {
		return HostPathElementName{}, refusal
	}
	if elementText == "." || elementText == ".." || filepath.Base(elementText) != elementText || filepath.IsAbs(elementText) || filepath.VolumeName(elementText) != "" || strings.ContainsAny(elementText, `/\`) {
		return HostPathElementName{}, &HostPathRefusal{HostPathRefusalCode: HostPathRefusalCodeElementUnsafe, pathText: elementText}
	}
	return HostPathElementName{elementText: elementText}, nil
}

// HostPathTextReadFof returns the element as given.
func (element HostPathElementName) HostPathElementNameTextReadFof() string {
	return element.elementText
}
