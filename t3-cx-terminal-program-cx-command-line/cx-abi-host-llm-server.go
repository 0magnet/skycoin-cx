package cx

// cxAbiHostLlmServer executes the commands of the host ABIs of the LLM,
// docs/CxHostAbiLlm.md. A cxabi.CxAbiLlmDecodeExecutor of the embedder runs the decodes.

import cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"

// cxAbiHostLlmServer runs the commands of the LLM for one program and gives every other
// command to its inner host.
type cxAbiHostLlmServer struct {
	cxAbiHostLlmServerInnerHost      cxabi.CxAbiHost
	cxAbiHostLlmServerInnerWait      cxabi.CxAbiHostClockWait
	cxAbiHostLlmServerDecodeExecutor cxabi.CxAbiLlmDecodeExecutor
	cxAbiHostLlmServerContexts       [cxabi.CxAbiLlmContextCountMaximum]cxAbiLlmContext
	cxAbiHostLlmServerDecodes        [cxabi.CxAbiLlmDecodeCountMaximum]cxAbiLlmDecode
	// cxAbiHostLlmServerTokens divides token_memory. Its gids stay inside of this host.
	cxAbiHostLlmServerTokens cxabi.CxAbiBufferMng
}

// cxAbiHostLlmServerMakeFof returns a host around inner. Without a decodeExecutor every
// llm-decode-queue_add-llm-context gives CxAbiCommandStructErrorCodeCommandUnsupported.
func cxAbiHostLlmServerMakeFof(inner cxabi.CxAbiHost, decodeExecutor cxabi.CxAbiLlmDecodeExecutor) *cxAbiHostLlmServer {
	innerWait, _ := inner.(cxabi.CxAbiHostClockWait)
	return &cxAbiHostLlmServer{cxAbiHostLlmServerInnerHost: inner, cxAbiHostLlmServerInnerWait: innerWait, cxAbiHostLlmServerDecodeExecutor: decodeExecutor}
}

// CxAbiHostCommandExecuteFon runs command. For a command of the LLM memory is token_memory.
func (host *cxAbiHostLlmServer) CxAbiHostCommandExecuteFon(command cxabi.CxAbiCommandStructBytes, memory []byte) bool {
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

// CxAbiHostCxIrRunStateStartFon returns the state of a new run, which the inner host
// may keep.
func (host *cxAbiHostLlmServer) CxAbiHostCxIrRunStateStartFon() *cxabi.CxAbiCxIrRunState {
	return cxabi.CxAbiHostCxIrRunStateStartFon(host.cxAbiHostLlmServerInnerHost)
}
