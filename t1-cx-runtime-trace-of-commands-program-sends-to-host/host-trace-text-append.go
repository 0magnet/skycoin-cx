package hosttrace

import (
	"strconv"

	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-runtime-commands-program-sends-to-host"
)

// HostTraceTextHeader starts the text form of a trace, which cx --trace
// writes. Each line after it is one entry, its fields separated by tabs,
// with \n, \t, \r and \\ escaped as in the tapes of the CX agents:
//
//	file SEQUENCE START DURATION KIND CODE HANDLE MODE COUNT PATH [BEFORE-FOUND BEFORE AFTER]
//	proc SEQUENCE START DURATION RUN-ERROR EXIT-CODE COMMAND DIRECTORY OUTPUT STDERR
//
// START is Unix nanoseconds, DURATION nanoseconds and KIND the name of
// the command kind. HANDLE is the file resource, - for a command that names
// a path instead. MODE is the open mode of a FileOpen, 0 otherwise. COUNT
// is the bytes read or written. The last three fields of a file line are
// only on the FileClose of a written file.
const HostTraceTextHeader HostTraceHeaderText = "# cx host trace 1\n"

// HostTraceHeaderText is the first line of the text form of a trace.
type HostTraceHeaderText string

// HostTraceHostCommandTextAppendFon appends the text line of entry, numbered sequence,
// to buffer.
func HostTraceHostCommandTextAppendFon(buffer []byte, sequence uint64, entry *HostTraceHostCommand) []byte {
	command, entryResult := entry.HostTraceHostCommandInput, entry.HostTraceHostCommandResult
	count, mode, resource, resourceNamed := int64(0), int64(0), command.HostCommandResource, true
	switch command.HostCommandTypeCode {
	case hostcommand.HostCommandTypeCodeFileOpen:
		mode, resource = command.HostCommandIntegers[0], entryResult.HostCommandResultResource
	case hostcommand.HostCommandTypeCodeFileRead, hostcommand.HostCommandTypeCodeFileReadAtOffset:
		count, resourceNamed = int64(len(entryResult.HostCommandResultBytes)), len(command.HostCommandBytes) == 0
	case hostcommand.HostCommandTypeCodeFileWrite, hostcommand.HostCommandTypeCodeFileWriteAtOffset:
		count = int64(len(command.HostCommandBytes))
	case hostcommand.HostCommandTypeCodeFileClose, hostcommand.HostCommandTypeCodeFileSeek, hostcommand.HostCommandTypeCodeFileSync:
	default:
		resourceNamed = false
	}
	buffer = append(buffer, "file\t"...)
	buffer = strconv.AppendUint(buffer, sequence, 10)
	buffer = append(buffer, '\t')
	buffer = strconv.AppendInt(buffer, entry.HostTraceHostCommandStartNano, 10)
	buffer = append(buffer, '\t')
	buffer = strconv.AppendInt(buffer, entry.HostTraceHostCommandDurationNano, 10)
	buffer = append(buffer, '\t')
	buffer = append(buffer, hostcommand.HostCommandTypeNameReadFof(command.HostCommandTypeCode)...)
	buffer = append(buffer, '\t')
	buffer = strconv.AppendInt(buffer, int64(entryResult.HostCommandResultCode), 10)
	buffer = append(buffer, '\t')
	if resourceNamed {
		buffer = strconv.AppendInt(buffer, resource, 10)
	} else {
		buffer = append(buffer, '-')
	}
	buffer = append(buffer, '\t')
	buffer = strconv.AppendInt(buffer, mode, 10)
	buffer = append(buffer, '\t')
	buffer = strconv.AppendInt(buffer, count, 10)
	buffer = append(buffer, '\t')
	buffer = HostTraceTextEscapedAppendFon(buffer, entry.HostTraceHostCommandPath)
	if entry.HostTraceHostCommandWritten {
		buffer = append(buffer, '\t')
		buffer = strconv.AppendBool(buffer, entry.HostTraceHostCommandContentBeforeFound)
		buffer = append(buffer, '\t')
		buffer = HostTraceTextEscapedAppendFon(buffer, entry.HostTraceHostCommandContentBefore)
		buffer = append(buffer, '\t')
		buffer = HostTraceTextEscapedAppendFon(buffer, entry.HostTraceHostCommandContentAfter)
	}
	return append(buffer, '\n')
}

// HostTraceOsCommandTextAppendFon appends the text line of run, numbered
// sequence, to buffer.
func HostTraceOsCommandTextAppendFon(buffer []byte, sequence uint64, run *HostTraceOsCommand) []byte {
	buffer = append(buffer, "proc\t"...)
	buffer = strconv.AppendUint(buffer, sequence, 10)
	buffer = append(buffer, '\t')
	buffer = strconv.AppendInt(buffer, run.HostTraceOsCommandStartNano, 10)
	buffer = append(buffer, '\t')
	buffer = strconv.AppendInt(buffer, run.HostTraceOsCommandDurationNano, 10)
	buffer = append(buffer, '\t')
	buffer = strconv.AppendInt(buffer, int64(run.HostTraceOsCommandErrorCode), 10)
	buffer = append(buffer, '\t')
	buffer = strconv.AppendInt(buffer, int64(run.HostTraceOsCommandExitCode), 10)
	buffer = append(buffer, '\t')
	buffer = HostTraceTextEscapedAppendFon(buffer, run.HostTraceOsCommandLineBytes)
	buffer = append(buffer, '\t')
	buffer = HostTraceTextEscapedAppendFon(buffer, run.HostTraceOsCommandDirectory)
	buffer = append(buffer, '\t')
	buffer = HostTraceTextEscapedAppendFon(buffer, run.HostTraceOsCommandOutputBytes)
	buffer = append(buffer, '\t')
	buffer = HostTraceTextEscapedAppendFon(buffer, run.HostTraceOsCommandStandardErrorBytes)
	return append(buffer, '\n')
}

// HostTraceTextEscapedAppendFon appends text to buffer with \n, \t, \r and \\
// escaped.
func HostTraceTextEscapedAppendFon(buffer []byte, text []byte) []byte {
	for _, c := range text {
		switch c {
		case '\\':
			buffer = append(buffer, '\\', '\\')
		case '\n':
			buffer = append(buffer, '\\', 'n')
		case '\t':
			buffer = append(buffer, '\\', 't')
		case '\r':
			buffer = append(buffer, '\\', 'r')
		default:
			buffer = append(buffer, c)
		}
	}
	return buffer
}
