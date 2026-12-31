package cxabi

// The package of cx-host-abi-llm-context, and its global that holds the tokens of
// every context and output of a program.
const (
	CxAbiPackageLlmContextNameText      = "cx_host_abi_llm_context"
	CxAbiPackageLlmAsynchronousNameText = "cx_host_abi_llm_asynchronous"
	CxAbiLlmTokenMemoryNameText         = "token_memory"
)

// CxAbiLlmTokenSizeBytes is the size of a token, an i32, and CxAbiLlmTokenMemoryTokenCount the count of
// tokens in token_memory, which has the size of byte_buffer_memory.
const (
	CxAbiLlmTokenSizeBytes        = 4
	CxAbiLlmTokenMemoryTokenCount = CxAbiBufferMemorySizeBytes / CxAbiLlmTokenSizeBytes
)

const (
	// CxAbiLlmContextCountMaximum is the most contexts of a program. Each takes at least
	// one page of token_memory, so the memory is full first.
	CxAbiLlmContextCountMaximum = CxAbiBufferCountMaximum
	// CxAbiLlmDecodeCountMaximum is the most decodes added and not removed. The
	// program cannot see which of them have an output.
	CxAbiLlmDecodeCountMaximum = 64
)
