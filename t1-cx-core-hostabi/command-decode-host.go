package hostabi

// CommandDecodeHost is a CommandHost whose decode_tokens-read runs only once the
// answer is there. A replay has none, as its record holds every answer.
type CommandDecodeHost interface {
	// CommandHostDecodeWaiting reports whether decodeGid names a decode without an
	// answer. Any other gid does not wait, and its command gives the error.
	CommandHostDecodeWaiting(decodeGid int64) bool
	// CommandHostDecodeWaitRun returns when there is an answer or after
	// CommandHostWaitEnd.
	CommandHostDecodeWaitRun(decodeGid int64)
}
