package netopcodes

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// NetOpcodeDispatch runs the opcode code of opcodetable.OpcodeGroupNet on its operands
// and reports false for any other opcode.
func NetOpcodeDispatch(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch code {
	case 805:
		OpNetSocketsSendQueuedBytesAndCollectEvents(prgrm, inputs, outputs)
	case 806:
		OpNetSocketEventBatchCountUnreadEvents(prgrm, inputs, outputs)
	case 807:
		OpNetSocketEventBatchReadNextEvent(prgrm, inputs, outputs)
	case 808:
		OpNetSocketEventBatchReadTimeInMilliseconds(prgrm, inputs, outputs)
	case 809:
		OpNetSocketEventReadBytes(prgrm, inputs, outputs)
	case 810:
		OpNetSocketSendQueueAppendBytes(prgrm, inputs, outputs)
	case 811:
		OpNetSocketClose(prgrm, inputs, outputs)
	case 812:
		OpNetSocketSetTimeoutInMilliseconds(prgrm, inputs, outputs)
	case 813:
		OpNetTcpSocketListen(prgrm, inputs, outputs)
	case 814:
		OpNetTcpSocketConnect(prgrm, inputs, outputs)
	case 815:
		OpNetUdpSocketBind(prgrm, inputs, outputs)
	case 816:
		OpNetUdpSocketConnect(prgrm, inputs, outputs)
	case 817:
		OpNetUdpSocketEventReadDatagram(prgrm, inputs, outputs)
	case 818:
		OpNetUdpSocketSendQueueAppendDatagram(prgrm, inputs, outputs)
	case 819:
		OpNetUdpPeerTableAddAddress(prgrm, inputs, outputs)
	case 1043:
		OpNetTcpSocketSetWaitForSlowReceiver(prgrm, inputs, outputs)
	case 1044:
		OpNetTcpSocketSetReceivePaused(prgrm, inputs, outputs)
	default:
		return false
	}
	return true
}
