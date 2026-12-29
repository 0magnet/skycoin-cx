//go:build !nocipher

package cipher

import (
	"crypto/hmac"
	"crypto/mlkem"
	"crypto/mlkem/mlkemtest"
	"crypto/sha256"

	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin/src/cipher"
	"golang.org/x/crypto/chacha20poly1305"
)

// The primitives of a Noise handshake as dmsg runs it (skycoin-cx#643):
// SHA-256, HMAC-SHA256, ChaCha20-Poly1305, secp256k1 ECDH and ML-KEM-768.

// OpCipherSha256DigestOfBytesComputeFof is cipher.Sha256DigestOfBytesComputeFof, the SHA-256 digest of a []ui8.
func OpCipherSha256DigestOfBytesComputeFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	digest := sha256.Sum256(cipherBytesView(prgrm, &inputs[0]))
	cipherBytesOutput(prgrm, &outputs[0], digest[:])
}

// HmacSha256OfBytes returns the HMAC-SHA256 of message under key (RFC 2104).
func HmacSha256OfBytes(key []byte, authenticatedBytes []byte) [sha256.Size]byte {
	var mac [sha256.Size]byte
	h := hmac.New(sha256.New, key)
	h.Write(authenticatedBytes)
	h.Sum(mac[:0])
	return mac
}

// OpCipherHmacSha256AuthenticationCodeComputeFof is cipher.HmacSha256AuthenticationCodeComputeFof(key, message).
// VIOLATION VMALLOC-025: crypto/hmac allocates its hashes, #643.
func OpCipherHmacSha256AuthenticationCodeComputeFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	mac := HmacSha256OfBytes(cipherBytesView(prgrm, &inputs[0]), cipherBytesView(prgrm, &inputs[1]))
	cipherBytesOutput(prgrm, &outputs[0], mac[:])
}

// ChaCha20Poly1305Seal returns plaintext sealed under the 32 byte key and the
// 12 byte nonce with associatedBytes (RFC 8439), and false for a key or nonce
// of another length.
func ChaCha20Poly1305Seal(key []byte, nonce []byte, associatedBytes []byte, plaintext []byte) ([]byte, bool) {
	if len(nonce) != chacha20poly1305.NonceSize {
		return nil, false
	}
	aead, err := chacha20poly1305.New(key)
	if err != nil {
		return nil, false
	}
	return aead.Seal(nil, nonce, plaintext, associatedBytes), true
}

// ChaCha20Poly1305Open returns the plaintext of ciphertext, and false when
// the tag does not verify or the key or nonce has another length.
func ChaCha20Poly1305Open(key []byte, nonce []byte, associatedBytes []byte, ciphertext []byte) ([]byte, bool) {
	if len(nonce) != chacha20poly1305.NonceSize {
		return nil, false
	}
	aead, err := chacha20poly1305.New(key)
	if err != nil {
		return nil, false
	}
	plaintext, err := aead.Open(nil, nonce, ciphertext, associatedBytes)
	return plaintext, err == nil
}

// OpCipherChaCha20Poly1305PlaintextEncryptFof is cipher.ChaCha20Poly1305PlaintextEncryptFof(key, nonce,
// associatedBytes, plaintext).
// VIOLATION VMALLOC-025: the AEAD and its output are Go memory, #643.
func OpCipherChaCha20Poly1305PlaintextEncryptFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	ciphertext, sealed := ChaCha20Poly1305Seal(cipherBytesView(prgrm, &inputs[0]), cipherBytesView(prgrm, &inputs[1]), cipherBytesView(prgrm, &inputs[2]), cipherBytesView(prgrm, &inputs[3]))
	cipherSliceOutput(prgrm, &outputs[0], ciphertext, sealed)
	outputs[1].BoolSet(prgrm, sealed)
}

// OpCipherChaCha20Poly1305CiphertextDecryptFof is cipher.ChaCha20Poly1305CiphertextDecryptFof(key, nonce,
// associatedBytes, ciphertext).
// VIOLATION VMALLOC-025: the AEAD and its output are Go memory, #643.
func OpCipherChaCha20Poly1305CiphertextDecryptFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	plaintext, opened := ChaCha20Poly1305Open(cipherBytesView(prgrm, &inputs[0]), cipherBytesView(prgrm, &inputs[1]), cipherBytesView(prgrm, &inputs[2]), cipherBytesView(prgrm, &inputs[3]))
	cipherSliceOutput(prgrm, &outputs[0], plaintext, opened)
	outputs[1].BoolSet(prgrm, opened)
}

// OpCipherSecp256k1PublicKeyFromSecretKeyDeriveFof is cipher.Secp256k1PublicKeyFromSecretKeyDeriveFof(secKey), the compressed
// public key of a secret key, and false for a key that is not valid.
// VIOLATION VMALLOC-024: secp256k1-go2 of Skycoin computes with math/big, #510.
func OpCipherSecp256k1PublicKeyFromSecretKeyDeriveFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	var secKey cipher.SecKey
	var pubKey cipher.PubKey
	derived := cipherArrayFromView(secKey[:], cipherBytesView(prgrm, &inputs[0]))
	if derived {
		var err error
		pubKey, err = cipher.PubKeyFromSecKey(secKey)
		derived = err == nil
	}
	cipherSliceOutput(prgrm, &outputs[0], pubKey[:], derived)
	outputs[1].BoolSet(prgrm, derived)
}

// EcdhSharedSecret returns cipher.ECDH of Skycoin, the SHA-256 of the
// compressed point secKey times pubKey, and false for a key that is not valid.
func EcdhSharedSecret(pubKeyView []byte, secKeyView []byte) ([]byte, bool) {
	var pubKey cipher.PubKey
	var secKey cipher.SecKey
	if !cipherArrayFromView(pubKey[:], pubKeyView) || !cipherArrayFromView(secKey[:], secKeyView) {
		return nil, false
	}
	secret, err := cipher.ECDH(pubKey, secKey)
	return secret, err == nil
}

// OpCipherSecp256k1SharedSecretDeriveFof is cipher.Secp256k1SharedSecretDeriveFof(pubKey, secKey).
// VIOLATION VMALLOC-024: secp256k1-go2 of Skycoin computes with math/big, #510.
func OpCipherSecp256k1SharedSecretDeriveFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	secret, derived := EcdhSharedSecret(cipherBytesView(prgrm, &inputs[0]), cipherBytesView(prgrm, &inputs[1]))
	cipherSliceOutput(prgrm, &outputs[0], secret, derived)
	outputs[1].BoolSet(prgrm, derived)
}

// OpCipherMlKem768KeyPairGenerateFon is cipher.MlKem768KeyPairGenerateFon(), a new
// random ML-KEM-768 encapsulation key and the 64 byte seed of its
// decapsulation key (FIPS 203).
// VIOLATION VMALLOC-025: crypto/mlkem keeps its keys in Go memory, #643.
func OpCipherMlKem768KeyPairGenerateFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	dk, err := mlkem.GenerateKey768()
	if err != nil {
		ast.RuntimeFaultRaise(prgrm, err)
		return
	}
	cipherBytesOutput(prgrm, &outputs[0], dk.EncapsulationKey().Bytes())
	cipherBytesOutput(prgrm, &outputs[1], dk.Bytes())
}

// MlKem768EncapsulationKeyOfSeed returns the encapsulation key of the
// decapsulation key seed, and false for a seed that is not 64 bytes.
func MlKem768EncapsulationKeyOfSeed(seed []byte) ([]byte, bool) {
	dk, err := mlkem.NewDecapsulationKey768(seed)
	if err != nil {
		return nil, false
	}
	return dk.EncapsulationKey().Bytes(), true
}

// OpCipherMlKem768EncapsulationKeyFromSeedDeriveFof is
// cipher.MlKem768EncapsulationKeyFromSeedDeriveFof(seed).
// VIOLATION VMALLOC-025: crypto/mlkem keeps its keys in Go memory, #643.
func OpCipherMlKem768EncapsulationKeyFromSeedDeriveFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	encapsulationKey, derived := MlKem768EncapsulationKeyOfSeed(cipherBytesView(prgrm, &inputs[0]))
	cipherSliceOutput(prgrm, &outputs[0], encapsulationKey, derived)
	outputs[1].BoolSet(prgrm, derived)
}

// MlKem768Encapsulate returns a shared key and its ciphertext for
// encapsulationKey. A random of 32 bytes replaces the random bytes of the
// encapsulation, which only known answer tests do; nil takes random bytes.
func MlKem768Encapsulate(encapsulationKey []byte, random []byte) (sharedKey []byte, ciphertext []byte, encapsulated bool) {
	ek, err := mlkem.NewEncapsulationKey768(encapsulationKey)
	if err != nil {
		return nil, nil, false
	}
	if random == nil {
		sharedKey, ciphertext = ek.Encapsulate()
		return sharedKey, ciphertext, true
	}
	sharedKey, ciphertext, err = mlkemtest.Encapsulate768(ek, random)
	return sharedKey, ciphertext, err == nil
}

// OpCipherMlKem768SharedKeyEncapsulateFon is cipher.MlKem768SharedKeyEncapsulateFon(encapsulationKey).
// VIOLATION VMALLOC-025: crypto/mlkem keeps its keys in Go memory, #643.
func OpCipherMlKem768SharedKeyEncapsulateFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	sharedKey, ciphertext, encapsulated := MlKem768Encapsulate(cipherBytesView(prgrm, &inputs[0]), nil)
	cipherSliceOutput(prgrm, &outputs[0], sharedKey, encapsulated)
	cipherSliceOutput(prgrm, &outputs[1], ciphertext, encapsulated)
	outputs[2].BoolSet(prgrm, encapsulated)
}

// OpCipherMlKem768SharedKeyFromRandomBytesEncapsulateFof is
// cipher.MlKem768SharedKeyFromRandomBytesEncapsulateFof(encapsulationKey, random), for known
// answer tests only. A random that is not 32 bytes does not encapsulate.
// VIOLATION VMALLOC-025: crypto/mlkem keeps its keys in Go memory, #643.
func OpCipherMlKem768SharedKeyFromRandomBytesEncapsulateFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	random := cipherBytesView(prgrm, &inputs[1])
	sharedKey, ciphertext, encapsulated := []byte(nil), []byte(nil), false
	if len(random) == 32 {
		sharedKey, ciphertext, encapsulated = MlKem768Encapsulate(cipherBytesView(prgrm, &inputs[0]), random)
	}
	cipherSliceOutput(prgrm, &outputs[0], sharedKey, encapsulated)
	cipherSliceOutput(prgrm, &outputs[1], ciphertext, encapsulated)
	outputs[2].BoolSet(prgrm, encapsulated)
}

// MlKem768Decapsulate returns the shared key of ciphertext under the
// decapsulation key seed, and false for a seed or ciphertext of the wrong
// length. A changed ciphertext gives another key, as FIPS 203 requires.
func MlKem768Decapsulate(seed []byte, ciphertext []byte) ([]byte, bool) {
	dk, err := mlkem.NewDecapsulationKey768(seed)
	if err != nil {
		return nil, false
	}
	sharedKey, err := dk.Decapsulate(ciphertext)
	return sharedKey, err == nil
}

// OpCipherMlKem768SharedKeyDecapsulateFof is cipher.MlKem768SharedKeyDecapsulateFof(seed, ciphertext).
// VIOLATION VMALLOC-025: crypto/mlkem keeps its keys in Go memory, #643.
func OpCipherMlKem768SharedKeyDecapsulateFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	sharedKey, decapsulated := MlKem768Decapsulate(cipherBytesView(prgrm, &inputs[0]), cipherBytesView(prgrm, &inputs[1]))
	cipherSliceOutput(prgrm, &outputs[0], sharedKey, decapsulated)
	outputs[1].BoolSet(prgrm, decapsulated)
}
