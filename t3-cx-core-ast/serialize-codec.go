package ast

// SerializeCodec compresses the serialized bytes, as t0-cx-compiler-compression does. The
// interface keeps the compressor out of the packages that only load programs.
type SerializeCodec interface {
	SerializedBytesCompressFon(src []byte) ([]byte, error)
	SerializedBytesDecompressFon(src []byte) ([]byte, error)
}
