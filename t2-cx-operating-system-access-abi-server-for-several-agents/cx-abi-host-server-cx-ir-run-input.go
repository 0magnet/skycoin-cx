package cxabihostserver

import (
	"context"
	"io"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"
)

// CxAbiHostServerCxIrRunInput is all that one run in the server gets.
type CxAbiHostServerCxIrRunInput struct {
	// CxAbiHostServerCxIrRunInputHost executes the commands of the run by function calls.
	CxAbiHostServerCxIrRunInputHost       cxabi.CxAbiHost
	CxAbiHostServerCxIrRunInputFileSystem *sandbox.FileSystemMemory
	CxAbiHostServerCxIrRunInputCxSource   []byte
	// CxAbiHostServerCxIrRunInputPrintedWriter takes what the run and its compiler print.
	CxAbiHostServerCxIrRunInputPrintedWriter io.Writer
	// CxAbiHostServerCxIrRunInputStop ends the run when it is done.
	CxAbiHostServerCxIrRunInputStop context.Context
	// CxAbiHostServerCxIrRunInputTurnQueue gives the run its turns with the other runs of the server.
	CxAbiHostServerCxIrRunInputTurnQueue *CxIrRunTurnQueue
}
