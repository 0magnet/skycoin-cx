package hostabi

// The package of cx-host-abi-llm-context, and its global that holds the tokens of
// every context and answer of a program.
const (
	PackageLlmContextNameText      = "cx_host_abi_llm_context"
	PackageLlmAsynchronousNameText = "cx_host_abi_llm_asynchronous"
	TokenMemoryNameText            = "token_memory"
)

// TokenSizeBytes is the size of a token, an i32, and TokenMemoryCount the count of
// tokens in token_memory, which has the size of buffer_memory.
const (
	TokenSizeBytes   = 4
	TokenMemoryCount = BufferMemorySizeBytes / TokenSizeBytes
)

const (
	// ContextCountMaximum is the most contexts of a program. Each takes at least
	// one page of token_memory, so the memory is full first.
	ContextCountMaximum = BufferTableCountMaximum
	// DecodeQueueCountMaximum is the most decodes added and not removed. The
	// program cannot see which of them have an answer.
	DecodeQueueCountMaximum = 64
)
