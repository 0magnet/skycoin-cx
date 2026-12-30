package ast

// The functions of this file remove an object and end the run when gid names none.

func (state *CxIrState) CxIrStateCXFunctionRemoveOrRunEnd(gid CXFunctionGid) {
	if !state.CXFunctionMng.CXFunctionRemove(gid) {
		cxIrStateGidReport(&state.CxIrStateRunInvariant, CXFunctionGidTypeNumber, int64(gid), len(state.CXFunctionMng.CXFunctionMngObjects))
	}
}

func (state *CxIrState) CxIrStateCXArgumentRemoveOrRunEnd(gid CXArgumentGid) {
	if !state.CXArgumentMng.CXArgumentRemove(gid) {
		cxIrStateGidReport(&state.CxIrStateRunInvariant, CXArgumentGidTypeNumber, int64(gid), len(state.CXArgumentMng.CXArgumentMngObjects))
	}
}

func (state *CxIrState) CxIrStateCXArgumentDebugRemoveOrRunEnd(gid CXArgumentDebugGid) {
	if !state.CXArgumentDebugMng.CXArgumentDebugRemove(gid) {
		cxIrStateGidReport(&state.CxIrStateRunInvariant, CXArgumentDebugGidTypeNumber, int64(gid), len(state.CXArgumentDebugMng.CXArgumentDebugMngObjects))
	}
}

func (state *CxIrState) CxIrStateCXTypeSignatureRemoveOrRunEnd(gid CXTypeSignatureGid) {
	if !state.CXTypeSignatureMng.CXTypeSignatureRemove(gid) {
		cxIrStateGidReport(&state.CxIrStateRunInvariant, CXTypeSignatureGidTypeNumber, int64(gid), len(state.CXTypeSignatureMng.CXTypeSignatureMngObjects))
	}
}
