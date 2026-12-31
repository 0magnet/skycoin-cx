//go:build !nocipher

package cipher

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// CipherOpcodeDispatch runs the opcode code of opcodetable.OpcodeGroupCipher on its operands
// and reports false for any other opcode.
func CipherOpcodeDispatch(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch code {
	case 796:
		OpCipherBlake3ComputeDigestOfBytes(prgrm, inputs, outputs)
	case 797:
		OpCipherBlake3HashStateCreate(prgrm, inputs, outputs)
	case 798:
		OpCipherBlake3HashStateAppendBytes(prgrm, inputs, outputs)
	case 799:
		OpCipherBlake3HashStateComputeDigest(prgrm, inputs, outputs)
	case 800:
		OpCipherBlake3HashStateRelease(prgrm, inputs, outputs)
	case 801:
		OpCipherSecp256k1SignatureVerify(prgrm, inputs, outputs)
	case 802:
		OpCipherSecp256k1PublicKeyRecoverFromSignature(prgrm, inputs, outputs)
	case 803:
		OpCipherSecp256k1SignatureCreate(prgrm, inputs, outputs)
	case 804:
		OpCipherSecp256k1KeyPairGenerate(prgrm, inputs, outputs)
	case 984:
		OpCipherSha256ComputeDigestOfBytes(prgrm, inputs, outputs)
	case 985:
		OpCipherHmacSha256ComputeAuthenticationCode(prgrm, inputs, outputs)
	case 986:
		OpCipherChaCha20Poly1305EncryptPlaintext(prgrm, inputs, outputs)
	case 987:
		OpCipherChaCha20Poly1305DecryptCiphertext(prgrm, inputs, outputs)
	case 988:
		OpCipherSecp256k1PublicKeyDeriveFromSecretKey(prgrm, inputs, outputs)
	case 989:
		OpCipherSecp256k1SharedSecretDerive(prgrm, inputs, outputs)
	case 990:
		OpCipherMlKem768KeyPairGenerate(prgrm, inputs, outputs)
	case 991:
		OpCipherMlKem768EncapsulationKeyDeriveFromSeed(prgrm, inputs, outputs)
	case 992:
		OpCipherMlKem768SharedKeyEncapsulate(prgrm, inputs, outputs)
	case 993:
		OpCipherMlKem768SharedKeyEncapsulateWithGivenRandomBytes(prgrm, inputs, outputs)
	case 994:
		OpCipherMlKem768SharedKeyDecapsulate(prgrm, inputs, outputs)
	default:
		return false
	}
	return true
}
