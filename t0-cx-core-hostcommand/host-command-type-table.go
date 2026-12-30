// Package hostcommand is the command layer of the CX execution environment,
// docs/Sandbox.md section 2. It holds the command kinds, the fixed shape
// HostCommand and HostCommandResult with their byte encoding, and the HostCommandExecutor
// interface that runs commands.
package hostcommand

// HostCommandTypeTable lists every kind in number order.
var HostCommandTypeTable = [...]HostCommandTypeTableRow{
	{HostCommandTypeCodeFileOpen, "FileOpen", HostCommandGroupFile, HostCommandClassHostState},
	{HostCommandTypeCodeFileClose, "FileClose", HostCommandGroupFile, HostCommandClassHostState},
	{HostCommandTypeCodeFileRead, "FileRead", HostCommandGroupFile, HostCommandClassHostState},
	{HostCommandTypeCodeFileWrite, "FileWrite", HostCommandGroupFile, HostCommandClassHostState},
	{HostCommandTypeCodeFileSeek, "FileSeek", HostCommandGroupFile, HostCommandClassHostState},
	{HostCommandTypeCodeFileSync, "FileSync", HostCommandGroupFile, HostCommandClassHostState},
	{HostCommandTypeCodeFileRemove, "FileRemove", HostCommandGroupFile, HostCommandClassHostState},
	{HostCommandTypeCodeDirectoryTreeCreate, "DirectoryTreeCreate", HostCommandGroupFile, HostCommandClassHostState},
	{HostCommandTypeCodeDirectoryTreeRemove, "DirectoryTreeRemove", HostCommandGroupFile, HostCommandClassHostState},
	{HostCommandTypeCodeDirectoryEntriesRead, "DirectoryEntriesRead", HostCommandGroupFile, HostCommandClassHostState},
	{HostCommandTypeCodeWorkingDirectoryRead, "WorkingDirectoryRead", HostCommandGroupFile, HostCommandClassHostState},
	{HostCommandTypeCodeFileReadAtOffset, "FileReadAtOffset", HostCommandGroupFile, HostCommandClassHostState},
	{HostCommandTypeCodeFileWriteAtOffset, "FileWriteAtOffset", HostCommandGroupFile, HostCommandClassHostState},

	{HostCommandTypeCodeNetSocketEventBatchUpdate, "NetUpdate", HostCommandGroupNet, HostCommandClassExternal},
	{HostCommandTypeCodeNetTCPListen, "NetTCPListen", HostCommandGroupNet, HostCommandClassExternal},
	{HostCommandTypeCodeNetTCPDial, "NetTCPDial", HostCommandGroupNet, HostCommandClassExternal},
	{HostCommandTypeCodeNetUDPListen, "NetUDPListen", HostCommandGroupNet, HostCommandClassExternal},
	{HostCommandTypeCodeNetUDPDial, "NetUDPDial", HostCommandGroupNet, HostCommandClassExternal},
	{HostCommandTypeCodeNetWrite, "NetWrite", HostCommandGroupNet, HostCommandClassOutput},
	{HostCommandTypeCodeNetUDPWriteTo, "NetUDPWriteTo", HostCommandGroupNet, HostCommandClassOutput},
	{HostCommandTypeCodeNetClose, "NetClose", HostCommandGroupNet, HostCommandClassExternal},
	{HostCommandTypeCodeNetTimeoutSet, "NetTimeoutSet", HostCommandGroupNet, HostCommandClassExternal},
	{HostCommandTypeCodeNetUDPPeerResolve, "NetUDPPeerResolve", HostCommandGroupNet, HostCommandClassExternal},

	{HostCommandTypeCodeOsCommandStart, "ProgramStart", HostCommandGroupOsCommand, HostCommandClassExternal},
	{HostCommandTypeCodeOsCommandStateRead, "ProgramStatus", HostCommandGroupOsCommand, HostCommandClassExternal},
	{HostCommandTypeCodeOsCommandKill, "ProgramKill", HostCommandGroupOsCommand, HostCommandClassExternal},
	{HostCommandTypeCodeOsCommandWait, "ProgramWait", HostCommandGroupOsCommand, HostCommandClassExternal},
	{HostCommandTypeCodeOsCommandOutputRead, "ProgramOutputRead", HostCommandGroupOsCommand, HostCommandClassExternal},

	{HostCommandTypeCodeShellScriptExecute, "ShellRun", HostCommandGroupShellScript, HostCommandClassHostState},

	{HostCommandTypeCodeTerminalArgumentRead, "TerminalArgumentRead", HostCommandGroupTerminal, HostCommandClassExternal},
	{HostCommandTypeCodeTerminalInputLineRead, "TerminalInputLineRead", HostCommandGroupTerminal, HostCommandClassExternal},
	{HostCommandTypeCodeTerminalOutputWrite, "TerminalOutputWrite", HostCommandGroupTerminal, HostCommandClassOutput},
	{HostCommandTypeCodeTerminalSizeGet, "TerminalSizeGet", HostCommandGroupTerminal, HostCommandClassExternal},
	{HostCommandTypeCodeTerminalRawSet, "TerminalRawSet", HostCommandGroupTerminal, HostCommandClassExternal},
	{HostCommandTypeCodeTerminalKeyRead, "TerminalKeyRead", HostCommandGroupTerminal, HostCommandClassExternal},
	{HostCommandTypeCodeTerminalControlWrite, "TerminalControlWrite", HostCommandGroupTerminal, HostCommandClassOutput},

	{HostCommandTypeCodeGraphicsWindowOpen, "GraphicsWindowOpen", HostCommandGroupGraphics, HostCommandClassExternal},
	{HostCommandTypeCodeGraphicsWindowClose, "GraphicsWindowClose", HostCommandGroupGraphics, HostCommandClassExternal},
	{HostCommandTypeCodeGraphicsFrameBegin, "GraphicsFrameBegin", HostCommandGroupGraphics, HostCommandClassExternal},
	{HostCommandTypeCodeGraphicsDraw, "GraphicsDraw", HostCommandGroupGraphics, HostCommandClassOutput},
	{HostCommandTypeCodeGraphicsFramePresent, "GraphicsFramePresent", HostCommandGroupGraphics, HostCommandClassOutput},

	{HostCommandTypeCodeInputPoll, "InputPoll", HostCommandGroupInput, HostCommandClassExternal},

	{HostCommandTypeCodeClockNow, "ClockNow", HostCommandGroupClock, HostCommandClassExternal},
	{HostCommandTypeCodeClockWait, "ClockSleep", HostCommandGroupClock, HostCommandClassExternal},

	{HostCommandTypeCodeRandomSeedRead, "RandomSeedRead", HostCommandGroupRandom, HostCommandClassExternal},

	{HostCommandTypeCodeEnvironmentVariableRead, "EnvironmentVariableRead", HostCommandGroupEnvironment, HostCommandClassExternal},
}
