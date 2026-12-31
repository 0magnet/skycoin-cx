package hostpath

import "fmt"

// HostPathRefusal is the error of a constructor of this package.
type HostPathRefusal struct {
	HostPathRefusalCode HostPathRefusalCode
	pathText            string
	// baseText and relativeByteCount describe a relative part that is too
	// long, and byteOffset is the offset in pathText of a refused byte.
	baseText          string
	relativeByteCount int
	byteOffset        int
}

func (refusal *HostPathRefusal) Error() string {
	switch refusal.HostPathRefusalCode {
	case HostPathRefusalCodeEmpty:
		return "empty path"
	case HostPathRefusalCodeTooLong:
		if refusal.baseText == "" {
			return fmt.Sprintf("path of %d bytes is longer than %d", len(refusal.pathText), HostPathLengthMaximum)
		}
		return fmt.Sprintf("path %q is %d bytes below %q, longer than %d", refusal.pathText, refusal.relativeByteCount, refusal.baseText, HostPathLengthMaximum)
	case HostPathRefusalCodeNul:
		return fmt.Sprintf("path %q holds a NUL byte", refusal.pathText)
	case HostPathRefusalCodeDirectory:
		return fmt.Sprintf("path %q names a directory, not a file", refusal.pathText)
	case HostPathRefusalCodeByteOutsidePrintableAscii:
		return fmt.Sprintf("path %q holds byte 0x%02x at offset %d, a path below the project, working or system directory holds only printable ASCII, 0x%02x to 0x%02x", refusal.pathText, refusal.pathText[refusal.byteOffset], refusal.byteOffset, pathByteAsciiPrintableFirstCode, pathByteAsciiPrintableLastCode)
	case HostPathRefusalCodeElementUnsafe:
		return fmt.Sprintf("unsafe name %q", refusal.pathText)
	}
	return fmt.Sprintf("path %q refused with code %d", refusal.pathText, refusal.HostPathRefusalCode)
}
