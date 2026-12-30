package netopcodes

import (
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t1-cx-core-networkbatch"
	"github.com/skycoin/skycoin-cx/t2-cx-core-runstate"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// netBufferView returns the bytes of the ui8 array or the elements of the
// []ui8 slice value, in place in program memory, or false after it raised the
// runtime error of any other buffer.
func netBufferView(prgrm *ast.CXProgram, cxValue *ast.CXValue) ([]byte, bool) {
	signature := cxValue.TypeSignature
	if signature.TypeGet(prgrm) == valuetypes.CxTypeCodeUi8 {
		switch signature.Type {
		case ast.TypeArrayAtomic:
			return prgrm.Memory[cxValue.Offset : cxValue.Offset+signature.ArraySizeGet(prgrm)], true
		case ast.TypeSliceAtomic:
			return cxValue.SliceBytesGet(prgrm), true
		}
	}
	ast.RuntimeFaultRaise(prgrm, netBufferTypeInvalid{})
	return nil, false
}

// netBufferLength clamps bufferUsedBytes, the length the program passes, to
// the buffer.
func netBufferLength(buffer []byte, bufferUsedBytes int32) []byte {
	return buffer[:max(0, min(int(bufferUsedBytes), len(buffer)))]
}

// OpNetSocketEventBatchUpdateFon is net.SocketsSendQueuedBytesAndCollectEvents. A replay that runs out of updates ends the
// program with a runtime error, since the program then differs from the
// recorded one.
func OpNetSocketEventBatchUpdateFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	waitMilliseconds := inputs[0].I32Get(prgrm)
	if waitMilliseconds != 0 {
		defer prgrm.ProgramRun.CxIrRunState.CxRunStateCodeSet(prgrm.ProgramRun.CxIrRunState.CxRunStateCodeSet(runstate.CxRunStateCodeHostAnswerWait))
	}
	count := prgrm.ProgramRun.CxIrRunNet.NetSocketEventBatchUpdateFon(waitMilliseconds)
	if count < 0 {
		ast.RuntimeFaultRaise(prgrm, networkbatch.NetCommandOutputFileDifferenceError{})
		return
	}
	outputs[0].I32Set(prgrm, count)
}

func OpNetSocketEventUnreadCountReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunNet.NetReadyCount())
}

func OpNetSocketEventNextReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	socketIndex, trigger, entryIndex, detail := prgrm.ProgramRun.CxIrRunNet.NetReadyNext()
	outputs[0].I32Set(prgrm, socketIndex)
	outputs[1].I32Set(prgrm, int32(trigger))
	outputs[2].I32Set(prgrm, entryIndex)
	outputs[3].I32Set(prgrm, detail)
}

func OpNetSocketEventBatchTimeInMillisecondsReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, prgrm.ProgramRun.CxIrRunNet.NetClock())
}

func OpNetSocketEventBytesReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	buffer, valid := netBufferView(prgrm, &inputs[2])
	if !valid {
		return
	}
	outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunNet.NetRead(inputs[0].I32Get(prgrm), inputs[1].I32Get(prgrm), buffer, inputs[3].I32Get(prgrm)))
}

func OpNetSocketSendQueueBytesAppendFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	buffer, valid := netBufferView(prgrm, &inputs[1])
	if !valid {
		return
	}
	buffer = netBufferLength(buffer, inputs[2].I32Get(prgrm))
	outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunNet.NetWrite(inputs[0].I32Get(prgrm), buffer))
}

func OpNetSocketCloseFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].BoolSet(prgrm, prgrm.ProgramRun.CxIrRunNet.NetClose(inputs[0].I32Get(prgrm)))
}

func OpNetSocketTimeoutInMillisecondsSetFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].BoolSet(prgrm, prgrm.ProgramRun.CxIrRunNet.NetTimeoutSet(inputs[0].I32Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpNetTcpSocketListenFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunNet.NetTCPListen(netAddress(prgrm, inputs)))
}

func OpNetTcpSocketConnectFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunNet.NetTCPDial(netAddress(prgrm, inputs)))
}

func OpNetUdpSocketBindFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunNet.NetUDPListen(netAddress(prgrm, inputs)))
}

func OpNetUdpSocketConnectFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunNet.NetUDPDial(netAddress(prgrm, inputs)))
}

func OpNetUdpSocketEventDatagramReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	buffer, valid := netBufferView(prgrm, &inputs[2])
	if !valid {
		return
	}
	readSizeBytes, peer := prgrm.ProgramRun.CxIrRunNet.NetUDPReadFrom(inputs[0].I32Get(prgrm), inputs[1].I32Get(prgrm), buffer, inputs[3].I32Get(prgrm))
	outputs[0].I32Set(prgrm, readSizeBytes)
	outputs[1].I32Set(prgrm, peer)
}

func OpNetUdpSocketSendQueueDatagramAppendFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	buffer, valid := netBufferView(prgrm, &inputs[2])
	if !valid {
		return
	}
	buffer = netBufferLength(buffer, inputs[3].I32Get(prgrm))
	outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunNet.NetUDPWriteTo(inputs[0].I32Get(prgrm), inputs[1].I32Get(prgrm), buffer))
}

func OpNetUdpPeerTableAddressAddFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunNet.NetUDPPeerResolve(netAddress(prgrm, inputs)))
}

// netAddress joins the host and port of inputs as Go's net package takes
// them.
func netAddress(prgrm *ast.CXProgram, inputs []ast.CXValue) []byte {
	return networkbatch.NetAddressAppend(nil, inputs[0].StrBytesGet(prgrm), inputs[1].I32Get(prgrm))
}

func OpNetTcpSocketSendWaitEnabledSetFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].BoolSet(prgrm, prgrm.ProgramRun.CxIrRunNet.NetWriteWaitSet(inputs[0].I32Get(prgrm), inputs[1].BoolGet(prgrm)))
}

func OpNetTcpSocketReceivePauseEnabledSetFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].BoolSet(prgrm, prgrm.ProgramRun.CxIrRunNet.NetReadPauseSet(inputs[0].I32Get(prgrm), inputs[1].BoolGet(prgrm)))
}
