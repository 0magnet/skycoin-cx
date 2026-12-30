//go:build !nocipher

package cipher

import (
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// CipherOpcodeDispatch runs the opcode code of opcodetable.OpcodeGroupCipher on its operands
// and reports false for any other opcode.
func CipherOpcodeDispatch(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch code {
	case 796:
		OpCipherBlake3DigestOfBytesComputeFof(prgrm, inputs, outputs)
	case 797:
		OpCipherBlake3HashStateCreateFon(prgrm, inputs, outputs)
	case 798:
		OpCipherBlake3HashStateBytesAppendFon(prgrm, inputs, outputs)
	case 799:
		OpCipherBlake3HashStateDigestComputeFof(prgrm, inputs, outputs)
	case 800:
		OpCipherBlake3HashStateReleaseFon(prgrm, inputs, outputs)
	case 801:
		OpCipherSecp256k1SignatureVerifyFof(prgrm, inputs, outputs)
	case 802:
		OpCipherSecp256k1PublicKeyFromSignatureRecoverFof(prgrm, inputs, outputs)
	case 803:
		OpCipherSecp256k1SignatureCreateFon(prgrm, inputs, outputs)
	case 804:
		OpCipherSecp256k1KeyPairGenerateFon(prgrm, inputs, outputs)
	case 984:
		OpCipherSha256DigestOfBytesComputeFof(prgrm, inputs, outputs)
	case 985:
		OpCipherHmacSha256AuthenticationCodeComputeFof(prgrm, inputs, outputs)
	case 986:
		OpCipherChaCha20Poly1305PlaintextEncryptFof(prgrm, inputs, outputs)
	case 987:
		OpCipherChaCha20Poly1305CiphertextDecryptFof(prgrm, inputs, outputs)
	case 988:
		OpCipherSecp256k1PublicKeyFromSecretKeyDeriveFof(prgrm, inputs, outputs)
	case 989:
		OpCipherSecp256k1SharedSecretDeriveFof(prgrm, inputs, outputs)
	case 990:
		OpCipherMlKem768KeyPairGenerateFon(prgrm, inputs, outputs)
	case 991:
		OpCipherMlKem768EncapsulationKeyFromSeedDeriveFof(prgrm, inputs, outputs)
	case 992:
		OpCipherMlKem768SharedKeyEncapsulateFon(prgrm, inputs, outputs)
	case 993:
		OpCipherMlKem768SharedKeyFromRandomBytesEncapsulateFof(prgrm, inputs, outputs)
	case 994:
		OpCipherMlKem768SharedKeyDecapsulateFof(prgrm, inputs, outputs)
	default:
		return false
	}
	return true
}
