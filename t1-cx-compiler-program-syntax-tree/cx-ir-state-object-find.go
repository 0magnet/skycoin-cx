package ast

// The functions of this file find an object and end the run when gid names none, so
// their callers use the result without a nil check. See docs/ObjectModel.md.

func (state *CxIrState) CxIrStateCXFunctionFindOrRunEnd(gid CXFunctionGid) *CXFunction {
	found := state.CXFunctionMng.CXFunctionFind(gid)
	if found == nil {
		cxIrStateGidReport(&state.CxIrStateRunInvariant, CXFunctionGidTypeNumber, int64(gid), len(state.CXFunctionMng.CXFunctionMngObjects))
	}
	return found
}

func (state *CxIrState) CxIrStateCXLineFindOrRunEnd(gid CXLineGid) *CXLine {
	found := state.CXLineMng.CXLineFind(gid)
	if found == nil {
		cxIrStateGidReport(&state.CxIrStateRunInvariant, CXLineGidTypeNumber, int64(gid), len(state.CXLineMng.CXLineMngObjects))
	}
	return found
}

func (state *CxIrState) CxIrStateCXArgumentFindOrRunEnd(gid CXArgumentGid) *CXArgument {
	found := state.CXArgumentMng.CXArgumentFind(gid)
	if found == nil {
		cxIrStateGidReport(&state.CxIrStateRunInvariant, CXArgumentGidTypeNumber, int64(gid), len(state.CXArgumentMng.CXArgumentMngObjects))
	}
	return found
}

func (state *CxIrState) CxIrStateCXArgumentDebugFindOrRunEnd(gid CXArgumentDebugGid) *CXArgumentDebug {
	found := state.CXArgumentDebugMng.CXArgumentDebugFind(gid)
	if found == nil {
		cxIrStateGidReport(&state.CxIrStateRunInvariant, CXArgumentDebugGidTypeNumber, int64(gid), len(state.CXArgumentDebugMng.CXArgumentDebugMngObjects))
	}
	return found
}

func (state *CxIrState) CxIrStateCXTypeSignatureFindOrRunEnd(gid CXTypeSignatureGid) *CXTypeSignature {
	found := state.CXTypeSignatureMng.CXTypeSignatureFind(gid)
	if found == nil {
		cxIrStateGidReport(&state.CxIrStateRunInvariant, CXTypeSignatureGidTypeNumber, int64(gid), len(state.CXTypeSignatureMng.CXTypeSignatureMngObjects))
	}
	return found
}

func (state *CxIrState) CxIrStateCXTypeSignatureArrayFindOrRunEnd(gid CXTypeSignatureArrayGid) *CXTypeSignatureArray {
	found := state.CXTypeSignatureArrayMng.CXTypeSignatureArrayFind(gid)
	if found == nil {
		cxIrStateGidReport(&state.CxIrStateRunInvariant, CXTypeSignatureArrayGidTypeNumber, int64(gid), len(state.CXTypeSignatureArrayMng.CXTypeSignatureArrayMngObjects))
	}
	return found
}

func (state *CxIrState) CxIrStateCXTypeSignatureStructFindOrRunEnd(gid CXTypeSignatureStructGid) *CXTypeSignatureStruct {
	found := state.CXTypeSignatureStructMng.CXTypeSignatureStructFind(gid)
	if found == nil {
		cxIrStateGidReport(&state.CxIrStateRunInvariant, CXTypeSignatureStructGidTypeNumber, int64(gid), len(state.CXTypeSignatureStructMng.CXTypeSignatureStructMngObjects))
	}
	return found
}
