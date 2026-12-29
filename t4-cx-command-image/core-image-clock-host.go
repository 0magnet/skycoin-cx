package main

import (
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
)

// cxAbiHostImageClock answers the wall clock command and no other. The host of
// t2-cx-host-cxabihostoperatingsystem is too large for a microcontroller.
type cxAbiHostImageClock struct{}

// CxAbiHostCommandStructAnswerFon answers command in place. It never ends the program.
func (cxAbiHostImageClock) CxAbiHostCommandStructAnswerFon(command cxabi.CxAbiCommandStructBytes, bufferMemory []byte) bool {
	if command.CxAbiCommandStructTypeCodeReadFof() == cxabi.CxAbiCommandStructTypeCodeClockWallNanosecondsRead {
		command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructClockWallNanosecondsReadNanosecondsOffset, time.Now().UnixNano())
	} else {
		command.CxAbiCommandStructErrorCodeWriteFon(cxabi.CxAbiCommandStructErrorCodeCommandUnsupported)
	}
	return true
}
