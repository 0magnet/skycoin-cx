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
	CxAbiCommandStructErrorCodeCommandUnsupported CxAbiCommandStructErrorCode = 9
	CxAbiCommandStructErrorCodeFileGidInvalid     CxAbiCommandStructErrorCode = 10
	CxAbiCommandStructErrorCodeFileMngFull        CxAbiCommandStructErrorCode = 11
	// CxAbiCommandStructErrorCodeFileAccessRefused is a read of a file opened to write, or a write to
	// one opened to read.
	CxAbiCommandStructErrorCodeFileAccessRefused CxAbiCommandStructErrorCode = 12
)

// The errors of the host ABIs of the LLM, docs/CxHostAbiLlm.md. The last two end the
// run at decode_tokens-read, see CxAbiCommandStructErrorCodeRunEndCheckFof.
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

// CxAbiCommandStructErrorCodeRunEndCheckFof reports whether the error ends the run like a runtime error.
func (commandError CxAbiCommandStructErrorCode) CxAbiCommandStructErrorCodeRunEndCheckFof() bool {
	return commandError == CxAbiCommandStructErrorCodeLlmDecodeContextTooLong || commandError == CxAbiCommandStructErrorCodeLlmDecodeRequestInvalid
}
