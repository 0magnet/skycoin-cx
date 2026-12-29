package main

import (
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
)

// cxAbiHostImageClock answers the wall clock command and no other. The host of
// t2-cx-host-cxabihostoperatingsystem is too large for a microcontroller.
type cxAbiHostImageClock struct{}

// CxAbiHostCommandExecuteFon answers command in place. It never ends the program.
func (cxAbiHostImageClock) CxAbiHostCommandExecuteFon(command cxabi.CxAbiCommandStructBytes, bufferMemory []byte) bool {
	if command.CxAbiCommandStructTypeCodeReadFof() == cxabi.CxAbiCommandStructTypeCodeClockWallReadNanoseconds {
		command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructClockWallReadNanosecondsOutputClockWallNanosecondsSince1970UtcOffset, time.Now().UnixNano())
	} else {
		command.CxAbiCommandStructErrorCodeWriteFon(cxabi.CxAbiCommandStructErrorCodeCommandUnsupported)
	}
	return true
}
