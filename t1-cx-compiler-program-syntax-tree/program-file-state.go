//go:build !nocxos && (!cxcore || cxcorelibraryfile)

// VIOLATION HOST-083: H, the program holds the open files and the file log. It moves to a host package.

package ast

import (
	"fmt"

	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-filetable"
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-core-sandbox"
	fileprovider "github.com/skycoin/skycoin-cx/t1-cx-runtime-file-command-executor"
)

// HostCommandFileExecutorState is the open files and the file log of one program run.
type ProgramFileState = fileprovider.HostCommandFileExecutorState

// ProgramFileGet returns the open file of fileIndex, a handle of prgrm, nil
// for one that is not open.
func (prgrm *CXProgram) ProgramFileGet(fileIndex int32) filetable.HostOpenFile {
	return prgrm.ProgramRun.CxIrRunFiles.HostCommandFileExecutorStateTable.FileGet(fileIndex)
}

// ProgramFileLogOf returns the file log of prgrm, off until
// ProgramFileLogEnable.
func (prgrm *CXProgram) ProgramFileLogOf() *sandbox.FileAccessLog {
	return &prgrm.ProgramRun.CxIrRunFiles.HostCommandFileExecutorStateLog
}

// ProgramFileLogEnable turns the file log of prgrm on or off, by os.FileAccessLogSetEnabled
// or cx --debug-file-access. It goes to the standard output of prgrm.
func (prgrm *CXProgram) ProgramFileLogEnable(enable bool) {
	prgrm.ProgramRun.CxIrRunFiles.HostCommandFileExecutorStateLog = sandbox.FileAccessLog{}
	if enable {
		prgrm.ProgramRun.CxIrRunFiles.HostCommandFileExecutorStateLog.FileAccessLogWriter = prgrm.ProgramStdoutWriterOf()
	}
}

// ProgramFilesClose ends the file library of prgrm after its run: it stops
// the CPU profiles prgrm left running and closes the files it left open.
func (prgrm *CXProgram) ProgramFilesClose() {
	if err := prgrm.ProgramRun.CxIrRunOsLibrary.OsLibraryProfileMng.OsProfilesStop(); err != nil {
		fmt.Fprintln(prgrm.ProgramStderrWriterOf(), err)
	}
	prgrm.ProgramRun.CxIrRunFiles.HostCommandFileExecutorStateTable.FileTableClose()
}

// programFileProviderPrepare points the provider of prgrm at its file system,
// open files and file log.
func (prgrm *CXProgram) programFileProviderPrepare() {
	prgrm.ProgramRun.cxIrRunFileProvider.HostCommandFileExecutorFileSystem = prgrm.ProgramRun.CxIrRunFileSystem
	prgrm.ProgramRun.cxIrRunFileProvider.HostCommandFileExecutorFiles = &prgrm.ProgramRun.CxIrRunFiles
}
