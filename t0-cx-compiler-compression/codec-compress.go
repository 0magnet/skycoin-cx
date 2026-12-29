// Package lz4codec holds the LZ4 block codec used to compress serialized CX
// programs. All of its state lives in an Lz4BlockCodec value that the caller creates,
// initializes, passes and closes explicitly.
package compression

import (
	"errors"
)

// MaxRatio bounds the output of an LZ4 block. A match length byte of 255 is
// the densest encoding, see https://github.com/lz4/lz4/blob/dev/doc/lz4_Block_format.md.
const MaxRatio = 255

var (
	// ErrNotInitialized is returned when an Lz4BlockCodec is used before Lz4BlockCodecBuffersAllocateFon.
	ErrNotInitialized = errors.New("lz4codec: codec is not initialized, call Lz4BlockCodecBuffersAllocateFon first")
	// ErrInitialized is returned when Lz4BlockCodecBuffersAllocateFon is called twice.
	ErrInitialized = errors.New("lz4codec: codec is already initialized")
	// ErrClosed is returned when an Lz4BlockCodec is used or initialized after Close.
	ErrClosed = errors.New("lz4codec: codec is closed")
	// ErrNilCodec is returned when a method is called on a nil *Lz4BlockCodec.
	ErrNilCodec = errors.New("lz4codec: nil codec")
)
