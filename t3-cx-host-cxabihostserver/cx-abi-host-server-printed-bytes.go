package cxabihostserver

import (
	"context"
	"io"
	"sync"
)

// cxAbiHostServerPrintedBytes keeps what one run prints. The run writes it and the server
// reads it meanwhile. A run that prints more than the maximum is stopped.
type cxAbiHostServerPrintedBytes struct {
	cxAbiHostServerPrintedBytesLock             sync.Mutex
	cxAbiHostServerPrintedBytesContent          []byte
	cxAbiHostServerPrintedBytesByteCountMaximum int
	cxAbiHostServerPrintedBytesRunStop          context.CancelFunc
}

func (printed *cxAbiHostServerPrintedBytes) Write(text []byte) (int, error) {
	printed.cxAbiHostServerPrintedBytesLock.Lock()
	defer printed.cxAbiHostServerPrintedBytesLock.Unlock()
	room := printed.cxAbiHostServerPrintedBytesByteCountMaximum - len(printed.cxAbiHostServerPrintedBytesContent)
	if len(text) > room {
		printed.cxAbiHostServerPrintedBytesContent = append(printed.cxAbiHostServerPrintedBytesContent, text[:room]...)
		printed.cxAbiHostServerPrintedBytesRunStop()
		return room, io.ErrShortWrite
	}
	printed.cxAbiHostServerPrintedBytesContent = append(printed.cxAbiHostServerPrintedBytesContent, text...)
	return len(text), nil
}

// cxAbiHostServerPrintedBytesReadFof copies the bytes from position on into target and
// returns their count.
func (printed *cxAbiHostServerPrintedBytes) cxAbiHostServerPrintedBytesReadFof(position int64, target []byte) int {
	printed.cxAbiHostServerPrintedBytesLock.Lock()
	defer printed.cxAbiHostServerPrintedBytesLock.Unlock()
	if position >= int64(len(printed.cxAbiHostServerPrintedBytesContent)) {
		return 0
	}
	return copy(target, printed.cxAbiHostServerPrintedBytesContent[position:])
}
