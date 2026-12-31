package cx

import (
	"bytes"
	"compress/flate"
	"errors"
	"io"
	"testing"

	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// programFlateCodec compresses serialized programs with DEFLATE. Every call fails with
// programFlateCodecError when that is set.
type programFlateCodec struct{ programFlateCodecError error }

func (codec programFlateCodec) SerializedBytesCompressFon(src []byte) ([]byte, error) {
	if codec.programFlateCodecError != nil {
		return nil, codec.programFlateCodecError
	}
	var compressed bytes.Buffer
	w, err := flate.NewWriter(&compressed, flate.BestSpeed)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(src); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return compressed.Bytes(), nil
}

func (codec programFlateCodec) SerializedBytesDecompressFon(src []byte) ([]byte, error) {
	if codec.programFlateCodecError != nil {
		return nil, codec.programFlateCodecError
	}
	return io.ReadAll(flate.NewReader(bytes.NewReader(src)))
}

// SerializedSizesOf used to read the section offsets out of the compressed output.
// See #80.
func TestFunctionalSerializeDebugInfoCompressed(t *testing.T) {
	c := programFlateCodec{}
	prgrm := sampleProgramWithRandomExpressionsMake(t, false)
	b, err := ast.CXProgramSerialize(prgrm, false, c)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := c.SerializedBytesDecompressFon(b)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ast.Deserialize(b, c)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got.ProgramMemoryInitial.ProgramMemoryInitialBytes, bytes.Trim(prgrm.ProgramMemoryInitial.ProgramMemoryInitialBytes, "\x00")) || got.ProgramMemoryInitial.ProgramMemoryInitialSizeBytes != prgrm.ProgramMemoryInitial.ProgramMemoryInitialSizeBytes {
		t.Fatal("compressed serialization did not keep the memory")
	}

	info, err := ast.SerializedSizesOf(prgrm, false, true)
	if err != nil {
		t.Fatal(err)
	}
	sum := info.Header + info.Program + info.Strings + info.Packages + info.Structs + info.Functions +
		info.Expressions + info.Arguments + info.TypeSignatures + info.Memory
	if sum != len(plain) {
		t.Fatalf("section sizes add up to %d, serialized program is %d bytes", sum, len(plain))
	}
}

// Deserialize ignored the decoder error. See #80.
func TestFunctionalDeserializeCompressed(t *testing.T) {
	c := programFlateCodec{}
	prgrm := sampleProgramWithRandomExpressionsMake(t, false)
	b, err := ast.CXProgramSerialize(prgrm, false, c)
	if err != nil {
		t.Fatal(err)
	}
	// OBJMODEL: state.CXProgramMng.CXProgramCreate(), phase 4 #371.
	// Now a constructor call, site S0016.
	got, err := ast.Deserialize(b, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Packages) != len(prgrm.Packages) {
		t.Fatalf("got %d packages, want %d", len(got.Packages), len(prgrm.Packages))
	}

	short, err := ast.CXProgramSerialize(prgrm, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	// OBJMODEL: state.CXProgramMng.CXProgramCreate(), phase 4 #371.
	// Now a constructor call, site S0017.
	if _, err := ast.Deserialize(short[:8], nil); err == nil {
		t.Fatal("want an error for truncated input")
	}
}

// The error of the codec reaches the caller.
func TestFunctionalSerializeCodecError(t *testing.T) {
	prgrm := sampleProgramWithRandomExpressionsMake(t, false)
	codec := programFlateCodec{programFlateCodecError: errors.New("the codec failed")}
	if _, err := ast.CXProgramSerialize(prgrm, false, codec); !errors.Is(err, codec.programFlateCodecError) {
		t.Errorf("CXProgramSerialize: got %v, want %v", err, codec.programFlateCodecError)
	}
	// OBJMODEL: state.CXProgramMng.CXProgramCreate(), phase 4 #371.
	// Now a constructor call, site S0018.
	if _, err := ast.Deserialize([]byte{0}, codec); !errors.Is(err, codec.programFlateCodecError) {
		t.Errorf("Deserialize: got %v, want %v", err, codec.programFlateCodecError)
	}
}

// A program serialized under another language version has different opcode
// numbers, so deserializing it must fail. See #183.
func TestFunctionalDeserializeRejectsOtherVersion(t *testing.T) {
	prgrm := sampleProgramWithRandomExpressionsMake(t, false)
	b, err := ast.CXProgramSerialize(prgrm, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	// OBJMODEL: state.CXProgramMng.CXProgramCreate(), phase 4 #371.
	// Now a constructor call, site S0019.
	got, err := ast.Deserialize(b, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != prgrm.Version {
		t.Fatalf("got version %d, want %d", got.Version, prgrm.Version)
	}

	prgrm.Version = 1
	if b, err = ast.CXProgramSerialize(prgrm, false, nil); err != nil {
		t.Fatal(err)
	}
	// OBJMODEL: state.CXProgramMng.CXProgramCreate(), phase 4 #371.
	// Now a constructor call, site S0020.
	if _, err := ast.Deserialize(b, nil); err == nil {
		t.Fatal("want an error for a program from another version")
	}
}
