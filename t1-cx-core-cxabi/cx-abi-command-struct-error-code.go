package cxabi

// CxAbiCommandStructErrorCode is the error field of a command. The numbers are fixed for
// life. A file command also gives the FileErrorCode numbers from 1001 on.
type CxAbiCommandStructErrorCode int64

const (
	CxAbiCommandStructErrorCodeNone CxAbiCommandStructErrorCode = 0
	// CxAbiCommandStructErrorCodeCommandStructRingFull is a command larger than the free part of the ring.
	CxAbiCommandStructErrorCodeCommandStructRingFull CxAbiCommandStructErrorCode = 1
	// CxAbiCommandStructErrorCodeInputOutOfRange is a negative size or time, or a start and count outside the
	// buffer or the bytes passed.
	CxAbiCommandStructErrorCodeInputOutOfRange    CxAbiCommandStructErrorCode = 2
	CxAbiCommandStructErrorCodeStringGidInvalid   CxAbiCommandStructErrorCode = 3
	CxAbiCommandStructErrorCodeStringMngFull      CxAbiCommandStructErrorCode = 4
	CxAbiCommandStructErrorCodeBufferGidInvalid   CxAbiCommandStructErrorCode = 5
	CxAbiCommandStructErrorCodeBufferMngFull      CxAbiCommandStructErrorCode = 6
	CxAbiCommandStructErrorCodeBufferMemoryFull   CxAbiCommandStructErrorCode = 7
	CxAbiCommandStructErrorCodeReferenceCountFull CxAbiCommandStructErrorCode = 8
	// CxAbiCommandStructErrorCodeCommandUnsupported is a command the host of the run does not execute.
	CxAbiCommandStructErrorCodeCommandUnsupported      CxAbiCommandStructErrorCode = 9
	CxAbiCommandStructErrorCodeOsFileDescriptorInvalid CxAbiCommandStructErrorCode = 10
	CxAbiCommandStructErrorCodeOsFileDescriptorMngFull CxAbiCommandStructErrorCode = 11
	// CxAbiCommandStructErrorCodeOsFileDescriptorAccessRefused is a read of a file opened to
	// write, or a write to one opened to read.
	CxAbiCommandStructErrorCodeOsFileDescriptorAccessRefused CxAbiCommandStructErrorCode = 12
)

// The errors of the host ABIs of the LLM, docs/CxHostAbiLlm.md. The last two end the
// run at llm-decode_read-decoded-tokens, see CxAbiCommandStructErrorCodeRunEndCheckFof.
const (
	CxAbiCommandStructErrorCodeLlmContextGidInvalid CxAbiCommandStructErrorCode = 13
	CxAbiCommandStructErrorCodeLlmTokenMemoryFull   CxAbiCommandStructErrorCode = 14
	// CxAbiCommandStructErrorCodeLlmDecodeGidInvalid is a gid of no decode, or of a removed one.
	CxAbiCommandStructErrorCodeLlmDecodeGidInvalid     CxAbiCommandStructErrorCode = 15
	CxAbiCommandStructErrorCodeLlmDecodeCountFull      CxAbiCommandStructErrorCode = 16
	CxAbiCommandStructErrorCodeLlmDecodeContextTooLong CxAbiCommandStructErrorCode = 17
	// CxAbiCommandStructErrorCodeLlmDecodeRequestInvalid is a request that the LLM can never decode,
	// such as a number that is no token of it.
	CxAbiCommandStructErrorCodeLlmDecodeRequestInvalid CxAbiCommandStructErrorCode = 18
)

// The errors of the commands of cx-abi-host-server, docs/CxAbiHostServer.md.
const (
	// CxAbiCommandStructErrorCodeHostStateGidInvalid is a gid of no environment, or of one that
	// the agent may not use.
	CxAbiCommandStructErrorCodeHostStateGidInvalid CxAbiCommandStructErrorCode = 19
	CxAbiCommandStructErrorCodeHostStateMngFull    CxAbiCommandStructErrorCode = 20
	// CxAbiCommandStructErrorCodeCxIrRunNotEnded is a start while the last run goes on.
	CxAbiCommandStructErrorCodeCxIrRunNotEnded CxAbiCommandStructErrorCode = 21
	// CxAbiCommandStructErrorCodeCxIrRunNotStarted is a read or stop before the first run.
	CxAbiCommandStructErrorCodeCxIrRunNotStarted CxAbiCommandStructErrorCode = 22
	// CxAbiCommandStructErrorCodeCxIrRunExitCodeReadWaiting is a second read of an exit code while
	// the first one waits.
	CxAbiCommandStructErrorCodeCxIrRunExitCodeReadWaiting CxAbiCommandStructErrorCode = 23
	CxAbiCommandStructErrorCodeAgentKeyInvalid            CxAbiCommandStructErrorCode = 24
	// CxAbiCommandStructErrorCodeAgentConnected is a key whose agent has a live connection.
	CxAbiCommandStructErrorCodeAgentConnected CxAbiCommandStructErrorCode = 25
)

// CxAbiCommandStructErrorCodeStandardInputReadFailed is an input that the host cannot read. Its
// end is no error.
const CxAbiCommandStructErrorCodeStandardInputReadFailed CxAbiCommandStructErrorCode = 26

// CxAbiCommandStructErrorCodeRunEndCheckFof reports whether the error ends the run like a runtime error.
func (commandError CxAbiCommandStructErrorCode) CxAbiCommandStructErrorCodeRunEndCheckFof() bool {
	return commandError == CxAbiCommandStructErrorCodeLlmDecodeContextTooLong || commandError == CxAbiCommandStructErrorCodeLlmDecodeRequestInvalid
}
