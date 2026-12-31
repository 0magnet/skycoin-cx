package ast

import (
	"fmt"

	assert "github.com/skycoin/skycoin-cx/t0-cx-runtime-invariant-asserts"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	stringpool "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-names-stored-once"
)

// CxIrState holds one manager of each IR object type and is the only owner of
// every IR object, see docs/ObjectModel.md. Until phase 5 of CXProgram a
// program reaches its state through CXProgram.CxIrState.
type CxIrState struct {
	// CxIrStateRunInvariant is what the checks of the run of this program
	// belong to, see docs/RunState.md.
	CxIrStateRunInvariant assert.RunInvariantState
	StringPool            stringpool.StringPool
	// SourceFileMng holds every source file path once, see #413.
	SourceFileMng SourceFileMng
	// CompileErrorList holds the compile errors found so far, see #413.
	CompileErrorList CompileErrorList
	// Names the compiler and the run start look up, interned by CxIrStateInit
	// so that they work on a frozen pool. Main names the main package and main.
	CxIrStateNameMain        stringpool.StringGid
	CxIrStateNameSysInit     stringpool.StringGid
	CxIrStateNameOsArgs      stringpool.StringGid
	CxIrStateNameOs          stringpool.StringGid
	CXProgramMng             CXProgramMng
	CXPackageMng             CXPackageMng
	CXFunctionMng            CXFunctionMng
	CXNativeFunctionMng      CXNativeFunctionMng
	CXStructMng              CXStructMng
	CXExpressionMng          CXExpressionMng
	CXAtomicOperatorMng      CXAtomicOperatorMng
	CXLineMng                CXLineMng
	CXArgumentMng            CXArgumentMng
	CXArgumentDebugMng       CXArgumentDebugMng
	CXTypeSignatureMng       CXTypeSignatureMng
	CXTypeSignatureArrayMng  CXTypeSignatureArrayMng
	CXTypeSignatureStructMng CXTypeSignatureStructMng
	CXCallMng                CXCallMng
	// CxIrStateGlobalsDeferred holds the globals whose type pass one cannot
	// read, until the inference pass types them.
	CxIrStateGlobalsDeferred []GlobalDeferred
	// CxIrStateGlobalInitializers holds the run of SysInitExpressions of each global.
	CxIrStateGlobalInitializers []GlobalInitializer
	// CxIrStateAffordanceLiterals holds the aff literals whose value is written
	// once every function body is compiled. It is not serialized.
	CxIrStateAffordanceLiterals []AffordanceLiteral
	// CxIrStateNativeNames caches the built-ins CXProgramNativeFind found by
	// name Gids. It is a compile cache and is not serialized.
	CxIrStateNativeNames map[NativeNameKey]NativeNameFound
	// CxIrStateGlobalConstants holds the globals a const declares, which no
	// statement assigns. It is a compile table and is not serialized.
	CxIrStateGlobalConstants map[GlobalConstantKey]bool
	// CxIrStateCompileTarget holds the facts a compile-time #if reads. It is
	// compile state and is not serialized.
	CxIrStateCompileTarget CompileTarget
	// CxIrStateCompileHost is what the caller gives the compiler of the computer.
	// It is compile state and is not serialized.
	CxIrStateCompileHost CompileHost
}

// CxIrStateInit makes the name pool and interns the names that the compiler and the start
// of a run look up. The managers need nothing, their zero value is empty.
func (state *CxIrState) CxIrStateInit() {
	run := &state.CxIrStateRunInvariant
	state.StringPool.StringPoolInit(1024, 16384)
	state.StringPool.StringPoolRunInvariant = run
	state.SourceFileMng.SourceFileMngInit(run, 16)
	state.CompileErrorList.CompileErrorListInit(16)
	state.CxIrStateNameMain = state.StringPool.StringPoolIntern([]byte(opcodetable.MainPackage))
	state.CxIrStateNameSysInit = state.StringPool.StringPoolIntern([]byte(opcodetable.SysInitFunction))
	state.CxIrStateNameOsArgs = state.StringPool.StringPoolIntern([]byte(opcodetable.OsArgs))
	state.CxIrStateNameOs = state.StringPool.StringPoolIntern([]byte(opcodetable.OsPackage))
}

// CxIrStateTeardown1 removes the program. Removing every object the
// program owns through the owner relations is #300, once they are Gids.
func (state *CxIrState) CxIrStateTeardown1() {
	for index, program := range state.CXProgramMng.CXProgramMngObjects {
		if program != nil {
			state.CXProgramMng.CXProgramRemove(state.CXProgramMng.CXProgramMngGids[index])
		}
	}
}

// CxIrStateTeardown2 checks that no manager holds an object and drops the lists.
func (state *CxIrState) CxIrStateTeardown2() {
	for _, teardownCount := range state.CxIrStateMngLens() {
		if teardownCount.LiveCount != 0 {
			cxIrStateTeardownReport(&state.CxIrStateRunInvariant, teardownCount)
		}
	}
	state.CXProgramMng = CXProgramMng{}
	state.CXPackageMng = CXPackageMng{}
	state.CXFunctionMng = CXFunctionMng{}
	state.CXNativeFunctionMng = CXNativeFunctionMng{}
	state.CXStructMng = CXStructMng{}
	state.CXExpressionMng = CXExpressionMng{}
	state.CXAtomicOperatorMng = CXAtomicOperatorMng{}
	state.CXLineMng = CXLineMng{}
	state.CXArgumentMng = CXArgumentMng{}
	state.CXArgumentDebugMng = CXArgumentDebugMng{}
	state.CXTypeSignatureMng = CXTypeSignatureMng{}
	state.CXTypeSignatureArrayMng = CXTypeSignatureArrayMng{}
	state.CXTypeSignatureStructMng = CXTypeSignatureStructMng{}
	state.CXCallMng = CXCallMng{}
}

// cxIrStateTeardownReport ends run, because a manager holds objects at the teardown.
//
//go:noinline
func cxIrStateTeardownReport(run *assert.RunInvariantState, teardownCount CxIrStateMngLen) {
	assert.RunInvariantTrue(run, false, assert.ViolationText(fmt.Sprintf("%sMng holds %d objects at the teardown", teardownCount.ObjectTypeName, teardownCount.LiveCount)))
}

// CxIrStateMngLens returns the object type and the object count of each manager. A place
// that is not free holds an object, or has used every generation and counts as one.
func (state *CxIrState) CxIrStateMngLens() []CxIrStateMngLen {
	return []CxIrStateMngLen{
		{"CXProgram", len(state.CXProgramMng.CXProgramMngObjects) - len(state.CXProgramMng.CXProgramMngFreeIndexes)},
		{"CXPackage", len(state.CXPackageMng.CXPackageMngObjects) - len(state.CXPackageMng.CXPackageMngFreeIndexes)},
		{"CXFunction", len(state.CXFunctionMng.CXFunctionMngObjects) - len(state.CXFunctionMng.CXFunctionMngFreeIndexes)},
		{"CXNativeFunction", len(state.CXNativeFunctionMng.CXNativeFunctionMngObjects) - len(state.CXNativeFunctionMng.CXNativeFunctionMngFreeIndexes)},
		{"CXStruct", len(state.CXStructMng.CXStructMngObjects) - len(state.CXStructMng.CXStructMngFreeIndexes)},
		{"CXExpression", len(state.CXExpressionMng.CXExpressionMngObjects) - len(state.CXExpressionMng.CXExpressionMngFreeIndexes)},
		{"CXAtomicOperator", len(state.CXAtomicOperatorMng.CXAtomicOperatorMngObjects) - len(state.CXAtomicOperatorMng.CXAtomicOperatorMngFreeIndexes)},
		{"CXLine", len(state.CXLineMng.CXLineMngObjects) - len(state.CXLineMng.CXLineMngFreeIndexes)},
		{"CXArgument", len(state.CXArgumentMng.CXArgumentMngObjects) - len(state.CXArgumentMng.CXArgumentMngFreeIndexes)},
		{"CXArgumentDebug", len(state.CXArgumentDebugMng.CXArgumentDebugMngObjects) - len(state.CXArgumentDebugMng.CXArgumentDebugMngFreeIndexes)},
		{"CXTypeSignature", len(state.CXTypeSignatureMng.CXTypeSignatureMngObjects) - len(state.CXTypeSignatureMng.CXTypeSignatureMngFreeIndexes)},
		{"CXTypeSignatureArray", len(state.CXTypeSignatureArrayMng.CXTypeSignatureArrayMngObjects) - len(state.CXTypeSignatureArrayMng.CXTypeSignatureArrayMngFreeIndexes)},
		{"CXTypeSignatureStruct", len(state.CXTypeSignatureStructMng.CXTypeSignatureStructMngObjects) - len(state.CXTypeSignatureStructMng.CXTypeSignatureStructMngFreeIndexes)},
		{"CXCall", len(state.CXCallMng.CXCallMngObjects) - len(state.CXCallMng.CXCallMngFreeIndexes)},
	}
}
