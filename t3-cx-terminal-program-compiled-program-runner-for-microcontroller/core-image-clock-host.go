package main

import (
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
)

// cxAbiHostImageClock answers the wall clock command and no other. The host of
// t2-cx-operating-system-access-abi-command-executor is too large for a microcontroller.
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
