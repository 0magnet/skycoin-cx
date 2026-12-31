package hostcommand

import "strconv"

// HostCommandTypeCode numbers a command. Numbers follow the rules of opcode
// numbers: fixed for life, never reused, stored in records.
type HostCommandTypeCode uint16

// HostCommand kinds, numbered by group in blocks of 100, docs/Sandbox.md
// section 2. A new kind takes the next free number of its group.
const (
	HostCommandTypeCodeFileOpen             HostCommandTypeCode = 101
	HostCommandTypeCodeFileClose            HostCommandTypeCode = 102
	HostCommandTypeCodeFileRead             HostCommandTypeCode = 103
	HostCommandTypeCodeFileWrite            HostCommandTypeCode = 104
	HostCommandTypeCodeFileSeek             HostCommandTypeCode = 105
	HostCommandTypeCodeFileSync             HostCommandTypeCode = 106
	HostCommandTypeCodeFileRemove           HostCommandTypeCode = 107
	HostCommandTypeCodeDirectoryTreeCreate  HostCommandTypeCode = 108
	HostCommandTypeCodeDirectoryTreeRemove  HostCommandTypeCode = 109
	HostCommandTypeCodeDirectoryEntriesRead HostCommandTypeCode = 110
	HostCommandTypeCodeWorkingDirectoryRead HostCommandTypeCode = 111
	// HostCommandTypeCodeFileReadAtOffset and HostCommandTypeCodeFileWriteAtOffset leave the
	// position of the file as it is.
	HostCommandTypeCodeFileReadAtOffset  HostCommandTypeCode = 112
	HostCommandTypeCodeFileWriteAtOffset HostCommandTypeCode = 113

	HostCommandTypeCodeNetSocketEventBatchUpdate HostCommandTypeCode = 201
	HostCommandTypeCodeNetTCPListen              HostCommandTypeCode = 202
	HostCommandTypeCodeNetTCPDial                HostCommandTypeCode = 203
	HostCommandTypeCodeNetUDPListen              HostCommandTypeCode = 204
	HostCommandTypeCodeNetUDPDial                HostCommandTypeCode = 205
	HostCommandTypeCodeNetWrite                  HostCommandTypeCode = 206
	HostCommandTypeCodeNetUDPWriteTo             HostCommandTypeCode = 207
	HostCommandTypeCodeNetClose                  HostCommandTypeCode = 208
	HostCommandTypeCodeNetTimeoutSet             HostCommandTypeCode = 209
	HostCommandTypeCodeNetUDPPeerResolve         HostCommandTypeCode = 210

	HostCommandTypeCodeOsCommandStart      HostCommandTypeCode = 301
	HostCommandTypeCodeOsCommandStateRead  HostCommandTypeCode = 302
	HostCommandTypeCodeOsCommandKill       HostCommandTypeCode = 303
	HostCommandTypeCodeOsCommandWait       HostCommandTypeCode = 304
	HostCommandTypeCodeOsCommandOutputRead HostCommandTypeCode = 305

	HostCommandTypeCodeShellScriptExecute HostCommandTypeCode = 401

	HostCommandTypeCodeTerminalArgumentRead  HostCommandTypeCode = 501
	HostCommandTypeCodeTerminalInputLineRead HostCommandTypeCode = 502
	HostCommandTypeCodeTerminalOutputWrite   HostCommandTypeCode = 503
	HostCommandTypeCodeTerminalSizeGet       HostCommandTypeCode = 504
	HostCommandTypeCodeTerminalRawSet        HostCommandTypeCode = 505
	HostCommandTypeCodeTerminalKeyRead       HostCommandTypeCode = 506
	HostCommandTypeCodeTerminalControlWrite  HostCommandTypeCode = 507

	HostCommandTypeCodeGraphicsWindowOpen   HostCommandTypeCode = 601
	HostCommandTypeCodeGraphicsWindowClose  HostCommandTypeCode = 602
	HostCommandTypeCodeGraphicsFrameBegin   HostCommandTypeCode = 603
	HostCommandTypeCodeGraphicsDraw         HostCommandTypeCode = 604
	HostCommandTypeCodeGraphicsFramePresent HostCommandTypeCode = 605

	HostCommandTypeCodeInputPoll HostCommandTypeCode = 701

	HostCommandTypeCodeClockNow  HostCommandTypeCode = 801
	HostCommandTypeCodeClockWait HostCommandTypeCode = 802

	HostCommandTypeCodeRandomSeedRead HostCommandTypeCode = 901

	HostCommandTypeCodeEnvironmentVariableRead HostCommandTypeCode = 1001
)

// HostCommandTypeNameReadFof returns the name of kind, or its number for a number that
// is not a kind.
func HostCommandTypeNameReadFof(kind HostCommandTypeCode) HostCommandTypeName {
	if row, found := HostCommandTypeTableRowFindFof(kind); found {
		return row.HostCommandTypeTableRowName
	}
	return HostCommandTypeName("kind-" + strconv.FormatUint(uint64(kind), 10))
}
