//go:build !nocipher

package cipher

import (
	"hash"

	"github.com/skycoin/skycoin-cx/t0-cx-core-digest"
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t1-cx-core-cipherstate"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin/src/cipher"
)

// HashTable holds the hashes of one run, by the slot of its HashState. Each
// hash is made once and reset for the next HashState of its slot.
type HashTable struct {
	HashTableHashes [cipherstate.HashStateMngCap]hash.Hash
	// HashTableGids is the HashState each hash belongs to. The vm takes a
	// state without this package, so another Gid means a new hash.
	HashTableGids [cipherstate.HashStateMngCap]cipherstate.HashStateGid
	// HashTableDigestScratch receives HashStateSum, so the sum
	// allocates nothing.
	HashTableDigestScratch [digest.CxHashSizeBytes]byte
}

// hashTableOf returns the hashes of the run of prgrm, made at first use.
func hashTableOf(prgrm *ast.CXProgram) *HashTable {
	state := &prgrm.ProgramRun.CxIrRunState.CxRunStateLibraries[opcodetable.LibraryCodeCipher]
	table, found := (*state).(*HashTable)
	if !found {
		table = &HashTable{}
		*state = table
	}
	return table
}

// cipherHashTaken returns the hash of a taken handle, or nil after it
// raised the runtime error of a handle that names no taken state.
func cipherHashTaken(prgrm *ast.CXProgram, hashStateIndex int32) hash.Hash {
	gid := prgrm.ProgramRun.CxIrRunState.HashStateMng.HashStateGidOfIndexFindFof(hashStateIndex)
	if gid == cipherstate.HashStateGidNil {
		ast.RuntimeFaultRaise(prgrm, cipherstate.HashStateInvalid{})
		return nil
	}
	table := hashTableOf(prgrm)
	if table.HashTableGids[hashStateIndex] != gid {
		if table.HashTableHashes[hashStateIndex] == nil {
			table.HashTableHashes[hashStateIndex] = digest.CxHashNew()
		}
		table.HashTableHashes[hashStateIndex].Reset()
		table.HashTableGids[hashStateIndex] = gid
	}
	return table.HashTableHashes[hashStateIndex]
}

// cipherBytesView returns the elements of the []ui8 value, a view of program
// memory. An allocation may move the slice, so a view is used before one.
func cipherBytesView(prgrm *ast.CXProgram, cxValue *ast.CXValue) []byte {
	return ast.SliceElementsGet(prgrm, cxValue.PtrGet(prgrm), 1)
}

// cipherBytesOutput writes a new []ui8 holding data to output. data is never
// a view of program memory, which the allocation may move.
// GCREACH: allocates the output byte slice, which adds to the GC pressure,
// see docs/GarbageCollector.md.
func cipherBytesOutput(prgrm *ast.CXProgram, output *ast.CXValue, content []byte) {
	slice := ast.SliceResizeEx(prgrm, 0, valuetypes.IntToPtrCast(len(content)), 1)
	if prgrm.RuntimeFaultRaised() {
		return
	}
	copy(ast.SliceElementsGet(prgrm, slice, 1), content)
	output.PtrSet(prgrm, slice)
}

// cipherArrayFromView copies view into array and reports whether its length
// is the length of array.
func cipherArrayFromView(array []byte, view []byte) bool {
	if len(view) != len(array) {
		return false
	}
	copy(array, view)
	return true
}

// SignatureVerify reports whether signature is a valid signature of
// hash by pubKey, as cipher.VerifyPubKeySignedHash of Skycoin decides. A
// hash, signature or key of the wrong length is not valid.
func SignatureVerify(hashView []byte, signatureView []byte, pubKeyView []byte) bool {
	var digest cipher.SHA256
	var signature cipher.Sig
	var pubKey cipher.PubKey
	if !cipherArrayFromView(digest[:], hashView) || !cipherArrayFromView(signature[:], signatureView) || !cipherArrayFromView(pubKey[:], pubKeyView) {
		return false
	}
	return cipher.VerifyPubKeySignedHash(pubKey, signature, digest) == nil
}

// OpCipherBlake3DigestOfBytesComputeFof is cipher.Blake3DigestOfBytesComputeFof, the digest of a []ui8.
func OpCipherBlake3DigestOfBytesComputeFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	digest := digest.CxHashOfBytes(cipherBytesView(prgrm, &inputs[0]))
	cipherBytesOutput(prgrm, &outputs[0], digest[:])
}

// OpCipherBlake3HashStateCreateFon is cipher.Blake3HashStateCreateFon, a new incremental hash.
func OpCipherBlake3HashStateCreateFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	hashStateIndex, free := prgrm.ProgramRun.CxIrRunState.HashStateMng.HashStateNew()
	if !free {
		ast.RuntimeFaultRaise(prgrm, cipherstate.HashStateTableFull{})
		return
	}
	outputs[0].I32Set(prgrm, hashStateIndex)
}

// OpCipherBlake3HashStateBytesAppendFon is cipher.Blake3HashStateBytesAppendFon, which adds a []ui8 to a
// state.
func OpCipherBlake3HashStateBytesAppendFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	if state := cipherHashTaken(prgrm, inputs[0].I32Get(prgrm)); state != nil {
		state.Write(cipherBytesView(prgrm, &inputs[1]))
	}
}

// OpCipherBlake3HashStateDigestComputeFof is cipher.Blake3HashStateDigestComputeFof, the digest of what was written
// to a state. The state stays as it is and takes more writes.
func OpCipherBlake3HashStateDigestComputeFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	state := cipherHashTaken(prgrm, inputs[0].I32Get(prgrm))
	if state == nil {
		return
	}
	digest := state.Sum(hashTableOf(prgrm).HashTableDigestScratch[:0])
	cipherBytesOutput(prgrm, &outputs[0], digest)
}

// OpCipherBlake3HashStateReleaseFon is cipher.Blake3HashStateReleaseFon, which frees a state.
func OpCipherBlake3HashStateReleaseFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	if !prgrm.ProgramRun.CxIrRunState.HashStateMng.HashStateIndexRelease(inputs[0].I32Get(prgrm)) {
		ast.RuntimeFaultRaise(prgrm, cipherstate.HashStateInvalid{})
	}
}

// OpCipherSecp256k1SignatureVerifyFof is cipher.Secp256k1SignatureVerifyFof(hash, signature, pubKey).
// VIOLATION VMALLOC-024: secp256k1-go2 of Skycoin computes with math/big, #510.
func OpCipherSecp256k1SignatureVerifyFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	valid := SignatureVerify(cipherBytesView(prgrm, &inputs[0]), cipherBytesView(prgrm, &inputs[1]), cipherBytesView(prgrm, &inputs[2]))
	outputs[0].BoolSet(prgrm, valid)
}

// OpCipherSecp256k1PublicKeyFromSignatureRecoverFof is cipher.Secp256k1PublicKeyFromSignatureRecoverFof(hash,
// signature), the public key that made signature, and false when there is
// none.
// VIOLATION VMALLOC-024: secp256k1-go2 of Skycoin computes with math/big, #510.
func OpCipherSecp256k1PublicKeyFromSignatureRecoverFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	var digest cipher.SHA256
	var signature cipher.Sig
	var pubKey cipher.PubKey
	recovered := cipherArrayFromView(digest[:], cipherBytesView(prgrm, &inputs[0])) && cipherArrayFromView(signature[:], cipherBytesView(prgrm, &inputs[1]))
	if recovered {
		var err error
		pubKey, err = cipher.PubKeyFromSig(signature, digest)
		recovered = err == nil
	}
	cipherSliceOutput(prgrm, &outputs[0], pubKey[:], recovered)
	outputs[1].BoolSet(prgrm, recovered)
}

// OpCipherSecp256k1SignatureCreateFon is cipher.Secp256k1SignatureCreateFon(hash, secKey), the signature
// of hash, and false for a secret key that is not valid or a hash of zeros.
// VIOLATION VMALLOC-024: secp256k1-go2 of Skycoin computes with math/big, #510.
func OpCipherSecp256k1SignatureCreateFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	var digest cipher.SHA256
	var secKey cipher.SecKey
	var signature cipher.Sig
	signed := cipherArrayFromView(digest[:], cipherBytesView(prgrm, &inputs[0])) && cipherArrayFromView(secKey[:], cipherBytesView(prgrm, &inputs[1]))
	if signed {
		var err error
		signature, err = cipher.SignHash(digest, secKey)
		signed = err == nil
	}
	cipherSliceOutput(prgrm, &outputs[0], signature[:], signed)
	outputs[1].BoolSet(prgrm, signed)
}

// OpCipherSecp256k1KeyPairGenerateFon is cipher.Secp256k1KeyPairGenerateFon, a new random public and
// secret key.
// VIOLATION VMALLOC-024: secp256k1-go2 of Skycoin computes with math/big, #510.
func OpCipherSecp256k1KeyPairGenerateFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	pubKey, secKey := cipher.GenerateKeyPair()
	cipherBytesOutput(prgrm, &outputs[0], pubKey[:])
	cipherBytesOutput(prgrm, &outputs[1], secKey[:])
}

// cipherSliceOutput writes data as a new []ui8 to output when written, and
// the nil slice otherwise.
// GCREACH: allocates the output byte slice through cipherBytesOutput, see
// docs/GarbageCollector.md.
func cipherSliceOutput(prgrm *ast.CXProgram, output *ast.CXValue, content []byte, written bool) {
	if !written {
		output.PtrSet(prgrm, 0)
		return
	}
	cipherBytesOutput(prgrm, output, content)
}

// LibraryStateRelease drops the hashes, which hold nothing of the host.
func (table *HashTable) LibraryStateRelease() {
	*table = HashTable{}
}
