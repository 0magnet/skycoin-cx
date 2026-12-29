// Package cxabihostllmserver answers the commands of the host ABIs of the LLM,
// docs/CxHostAbiLlm.md. A cxabi.CxAbiLlmDecodeExecutor of the embedder runs the decodes.
package cxabihostllmserver

import cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"

// CxAbiHostLlmServer runs the commands of the LLM for one program and gives every other
// command to its inner host.
type CxAbiHostLlmServer struct {
	cxAbiHostLlmServerInnerHost      cxabi.CxAbiHost
	cxAbiHostLlmServerInnerWait      cxabi.CxAbiHostClockWait
	cxAbiHostLlmServerDecodeExecutor cxabi.CxAbiLlmDecodeExecutor
	cxAbiHostLlmServerContexts       [cxabi.CxAbiLlmContextCountMaximum]cxAbiLlmContext
	cxAbiHostLlmServerDecodes        [cxabi.CxAbiLlmDecodeCountMaximum]cxAbiLlmDecode
	// cxAbiHostLlmServerTokens divides token_memory. Its gids stay inside of this host.
	cxAbiHostLlmServerTokens cxabi.CxAbiBufferMng
}

// CxAbiHostLlmServerMakeFof returns a host around inner. Without a decodeExecutor every
// decode-queue_context-add gives CxAbiCommandStructErrorCodeCommandUnsupported.
func CxAbiHostLlmServerMakeFof(inner cxabi.CxAbiHost, decodeExecutor cxabi.CxAbiLlmDecodeExecutor) *CxAbiHostLlmServer {
	innerWait, _ := inner.(cxabi.CxAbiHostClockWait)
	return &CxAbiHostLlmServer{cxAbiHostLlmServerInnerHost: inner, cxAbiHostLlmServerInnerWait: innerWait, cxAbiHostLlmServerDecodeExecutor: decodeExecutor}
}

// CxAbiHostCommandStructAnswerFon runs command. For a command of the LLM memory is token_memory.
func (host *CxAbiHostLlmServer) CxAbiHostCommandStructAnswerFon(command cxabi.CxAbiCommandStructBytes, memory []byte) bool {
	switch command.CxAbiCommandStructTypeCodeReadFof() {
	case cxabi.CxAbiCommandStructTypeCodeLlmContextContextCreate:
		host.contextCreate(command, memory)
	case cxabi.CxAbiCommandStructTypeCodeLlmContextContextRemove:
		host.contextRemove(command)
	case cxabi.CxAbiCommandStructTypeCodeLlmAsynchronousDecodeQueueContextAdd:
		host.decodeQueueContextAdd(command, memory)
	case cxabi.CxAbiCommandStructTypeCodeLlmAsynchronousDecodeTokensRead:
		host.decodeTokensRead(command, memory)
	case cxabi.CxAbiCommandStructTypeCodeLlmAsynchronousDecodeQueueContextRemove:
		host.decodeQueueContextRemove(command)
	default:
		return host.cxAbiHostLlmServerInnerHost.CxAbiHostCommandStructAnswerFon(command, memory)
	}
	return true
}

// CxAbiHostProgramRunStateStartFon returns the state of a new run, which the inner host
// may keep.
func (host *CxAbiHostLlmServer) CxAbiHostProgramRunStateStartFon() *cxabi.CxAbiProgramRunState {
	return cxabi.CxAbiHostProgramRunStateStartFon(host.cxAbiHostLlmServerInnerHost)
}
