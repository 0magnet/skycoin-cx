package netopcodes

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	networkbatch "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-network-sockets"
	runstate "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-state-outside-memory"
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

// OpNetSocketsSendQueuedBytesAndCollectEvents is net.SocketsSendQueuedBytesAndCollectEvents. A replay that runs out of updates ends the
// program with a runtime error, since the program then differs from the
// recorded one.
func OpNetSocketsSendQueuedBytesAndCollectEvents(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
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

func OpNetSocketEventBatchCountUnreadEvents(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunNet.NetReadyCount())
}

func OpNetSocketEventBatchReadNextEvent(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	socketIndex, trigger, entryIndex, detail := prgrm.ProgramRun.CxIrRunNet.NetReadyNext()
	outputs[0].I32Set(prgrm, socketIndex)
	outputs[1].I32Set(prgrm, int32(trigger))
	outputs[2].I32Set(prgrm, entryIndex)
	outputs[3].I32Set(prgrm, detail)
}

func OpNetSocketEventBatchReadTimeInMilliseconds(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, prgrm.ProgramRun.CxIrRunNet.NetClock())
}

func OpNetSocketEventReadBytes(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	buffer, valid := netBufferView(prgrm, &inputs[2])
	if !valid {
		return
	}
	outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunNet.NetRead(inputs[0].I32Get(prgrm), inputs[1].I32Get(prgrm), buffer, inputs[3].I32Get(prgrm)))
}

func OpNetSocketSendQueueAppendBytes(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	buffer, valid := netBufferView(prgrm, &inputs[1])
	if !valid {
		return
	}
	buffer = netBufferLength(buffer, inputs[2].I32Get(prgrm))
	outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunNet.NetWrite(inputs[0].I32Get(prgrm), buffer))
}

func OpNetSocketClose(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].BoolSet(prgrm, prgrm.ProgramRun.CxIrRunNet.NetClose(inputs[0].I32Get(prgrm)))
}

func OpNetSocketSetTimeoutInMilliseconds(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].BoolSet(prgrm, prgrm.ProgramRun.CxIrRunNet.NetTimeoutSet(inputs[0].I32Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpNetTcpSocketListen(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunNet.NetTCPListen(netAddress(prgrm, inputs)))
}

func OpNetTcpSocketConnect(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunNet.NetTCPDial(netAddress(prgrm, inputs)))
}

func OpNetUdpSocketBind(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunNet.NetUDPListen(netAddress(prgrm, inputs)))
}

func OpNetUdpSocketConnect(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunNet.NetUDPDial(netAddress(prgrm, inputs)))
}

func OpNetUdpSocketEventReadDatagram(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	buffer, valid := netBufferView(prgrm, &inputs[2])
	if !valid {
		return
	}
	readSizeBytes, peer := prgrm.ProgramRun.CxIrRunNet.NetUDPReadFrom(inputs[0].I32Get(prgrm), inputs[1].I32Get(prgrm), buffer, inputs[3].I32Get(prgrm))
	outputs[0].I32Set(prgrm, readSizeBytes)
	outputs[1].I32Set(prgrm, peer)
}

func OpNetUdpSocketSendQueueAppendDatagram(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	buffer, valid := netBufferView(prgrm, &inputs[2])
	if !valid {
		return
	}
	buffer = netBufferLength(buffer, inputs[3].I32Get(prgrm))
	outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunNet.NetUDPWriteTo(inputs[0].I32Get(prgrm), inputs[1].I32Get(prgrm), buffer))
}

func OpNetUdpPeerTableAddAddress(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunNet.NetUDPPeerResolve(netAddress(prgrm, inputs)))
}

// netAddress joins the host and port of inputs as Go's net package takes
// them.
func netAddress(prgrm *ast.CXProgram, inputs []ast.CXValue) []byte {
	return networkbatch.NetAddressAppend(nil, inputs[0].StrBytesGet(prgrm), inputs[1].I32Get(prgrm))
}

func OpNetTcpSocketSetWaitForSlowReceiver(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].BoolSet(prgrm, prgrm.ProgramRun.CxIrRunNet.NetWriteWaitSet(inputs[0].I32Get(prgrm), inputs[1].BoolGet(prgrm)))
}

func OpNetTcpSocketSetReceivePaused(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].BoolSet(prgrm, prgrm.ProgramRun.CxIrRunNet.NetReadPauseSet(inputs[0].I32Get(prgrm), inputs[1].BoolGet(prgrm)))
}
