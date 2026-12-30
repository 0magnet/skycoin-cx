package netopcodes

import (
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// NetOpcodeDispatch runs the opcode code of opcodetable.OpcodeGroupNet on its operands
// and reports false for any other opcode.
func NetOpcodeDispatch(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch code {
	case 805:
		OpNetSocketEventBatchUpdateFon(prgrm, inputs, outputs)
	case 806:
		OpNetSocketEventUnreadCountReadFof(prgrm, inputs, outputs)
	case 807:
		OpNetSocketEventNextReadFon(prgrm, inputs, outputs)
	case 808:
		OpNetSocketEventBatchTimeInMillisecondsReadFof(prgrm, inputs, outputs)
	case 809:
		OpNetSocketEventBytesReadFon(prgrm, inputs, outputs)
	case 810:
		OpNetSocketSendQueueBytesAppendFon(prgrm, inputs, outputs)
	case 811:
		OpNetSocketCloseFon(prgrm, inputs, outputs)
	case 812:
		OpNetSocketTimeoutInMillisecondsSetFon(prgrm, inputs, outputs)
	case 813:
		OpNetTcpSocketListenFon(prgrm, inputs, outputs)
	case 814:
		OpNetTcpSocketConnectFon(prgrm, inputs, outputs)
	case 815:
		OpNetUdpSocketBindFon(prgrm, inputs, outputs)
	case 816:
		OpNetUdpSocketConnectFon(prgrm, inputs, outputs)
	case 817:
		OpNetUdpSocketEventDatagramReadFon(prgrm, inputs, outputs)
	case 818:
		OpNetUdpSocketSendQueueDatagramAppendFon(prgrm, inputs, outputs)
	case 819:
		OpNetUdpPeerTableAddressAddFon(prgrm, inputs, outputs)
	case 1043:
		OpNetTcpSocketSendWaitEnabledSetFon(prgrm, inputs, outputs)
	case 1044:
		OpNetTcpSocketReceivePauseEnabledSetFon(prgrm, inputs, outputs)
	default:
		return false
	}
	return true
}
