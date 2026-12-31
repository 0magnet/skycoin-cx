package fileprovider

import (
	"io"

	sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"
)

// fileWriteAtOffset writes content at offset and leaves the position of file. WriteAt of Go does
// not count the bytes before an error, such as a full disk, so a failed one is written again.
func fileWriteAtOffset(file sandbox.HostOpenFile, content []byte, offset int64) (int, error) {
	written, writeError := file.WriteAt(content, offset)
	if writeError == nil {
		return written, nil
	}
	position, err := file.Seek(0, io.SeekCurrent)
	if err != nil {
		return written, writeError
	}
	if _, err := file.Seek(offset, io.SeekStart); err != nil {
		return written, writeError
	}
	written, writeError = file.Write(content)
	if _, err := file.Seek(position, io.SeekStart); writeError == nil {
		writeError = err
	}
	return written, writeError
}
