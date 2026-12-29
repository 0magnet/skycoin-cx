// Package cxabihostllmserver executes the commands of the host ABIs of the LLM,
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
// llm-decode-queue_add-llm-context gives CxAbiCommandStructErrorCodeCommandUnsupported.
func CxAbiHostLlmServerMakeFof(inner cxabi.CxAbiHost, decodeExecutor cxabi.CxAbiLlmDecodeExecutor) *CxAbiHostLlmServer {
	innerWait, _ := inner.(cxabi.CxAbiHostClockWait)
	return &CxAbiHostLlmServer{cxAbiHostLlmServerInnerHost: inner, cxAbiHostLlmServerInnerWait: innerWait, cxAbiHostLlmServerDecodeExecutor: decodeExecutor}
}

// CxAbiHostCommandExecuteFon runs command. For a command of the LLM memory is token_memory.
func (host *CxAbiHostLlmServer) CxAbiHostCommandExecuteFon(command cxabi.CxAbiCommandStructBytes, memory []byte) bool {
	switch command.CxAbiCommandStructTypeCodeReadFof() {
	case cxabi.CxAbiCommandStructTypeCodeLlmContextCreate:
		host.contextCreate(command, memory)
	case cxabi.CxAbiCommandStructTypeCodeLlmContextRemove:
		host.contextRemove(command)
	case cxabi.CxAbiCommandStructTypeCodeLlmDecodeQueueAddLlmContext:
		host.decodeQueueContextAdd(command, memory)
	case cxabi.CxAbiCommandStructTypeCodeLlmDecodeReadDecodedTokens:
		host.decodeTokensRead(command, memory)
	case cxabi.CxAbiCommandStructTypeCodeLlmDecodeQueueRemoveLlmDecode:
		host.decodeQueueContextRemove(command)
	default:
		return host.cxAbiHostLlmServerInnerHost.CxAbiHostCommandExecuteFon(command, memory)
	}
	return true
}

// CxAbiHostProgramRunStateStartFon returns the state of a new run, which the inner host
// may keep.
func (host *CxAbiHostLlmServer) CxAbiHostProgramRunStateStartFon() *cxabi.CxAbiProgramRunState {
	return cxabi.CxAbiHostProgramRunStateStartFon(host.cxAbiHostLlmServerInnerHost)
}
