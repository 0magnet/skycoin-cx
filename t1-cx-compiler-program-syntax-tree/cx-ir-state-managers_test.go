package ast

import (
	"testing"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// managerTest calls one manager with gids of any type.
type managerTest struct {
	objectTypeName valuetypes.CXTypeName
	typeNumber     uint8
	create         func() int64
	find           func(gid int64) any
	remove         func(gid int64) bool
	// generationSet moves the object in place index to generation.
	generationSet func(generation uint32, index uint32) int64
}

// managerTestsMake returns a row for each manager of an empty state.
func managerTestsMake() []managerTest {
	state := &CxIrState{}
	return []managerTest{
		{
			"CXProgram", CXProgramGidTypeNumber,
			func() int64 { return int64(state.CXProgramMng.CXProgramCreate()) },
			func(gid int64) any {
				if object := state.CXProgramMng.CXProgramFind(CXProgramGid(gid)); object != nil {
					return object
				}
				return nil
			},
			func(gid int64) bool { return state.CXProgramMng.CXProgramRemove(CXProgramGid(gid)) },
			func(generation uint32, index uint32) int64 {
				state.CXProgramMng.CXProgramMngGids[index] = CXProgramGidMake(generation, index)
				return int64(state.CXProgramMng.CXProgramMngGids[index])
			},
		},
		{
			"CXPackage", CXPackageGidTypeNumber,
			func() int64 { return int64(state.CXPackageMng.CXPackageCreate()) },
			func(gid int64) any {
				if object := state.CXPackageMng.CXPackageFind(CXPackageGid(gid)); object != nil {
					return object
				}
				return nil
			},
			func(gid int64) bool { return state.CXPackageMng.CXPackageRemove(CXPackageGid(gid)) },
			func(generation uint32, index uint32) int64 {
				state.CXPackageMng.CXPackageMngGids[index] = CXPackageGidMake(generation, index)
				return int64(state.CXPackageMng.CXPackageMngGids[index])
			},
		},
		{
			"CXFunction", CXFunctionGidTypeNumber,
			func() int64 { return int64(state.CXFunctionMng.CXFunctionCreate()) },
			func(gid int64) any {
				if object := state.CXFunctionMng.CXFunctionFind(CXFunctionGid(gid)); object != nil {
					return object
				}
				return nil
			},
			func(gid int64) bool { return state.CXFunctionMng.CXFunctionRemove(CXFunctionGid(gid)) },
			func(generation uint32, index uint32) int64 {
				state.CXFunctionMng.CXFunctionMngGids[index] = CXFunctionGidMake(generation, index)
				return int64(state.CXFunctionMng.CXFunctionMngGids[index])
			},
		},
		{
			"CXNativeFunction", CXNativeFunctionGidTypeNumber,
			func() int64 { return int64(state.CXNativeFunctionMng.CXNativeFunctionCreate()) },
			func(gid int64) any {
				if object := state.CXNativeFunctionMng.CXNativeFunctionFind(CXNativeFunctionGid(gid)); object != nil {
					return object
				}
				return nil
			},
			func(gid int64) bool {
				return state.CXNativeFunctionMng.CXNativeFunctionRemove(CXNativeFunctionGid(gid))
			},
			func(generation uint32, index uint32) int64 {
				state.CXNativeFunctionMng.CXNativeFunctionMngGids[index] = CXNativeFunctionGidMake(generation, index)
				return int64(state.CXNativeFunctionMng.CXNativeFunctionMngGids[index])
			},
		},
		{
			"CXStruct", CXStructGidTypeNumber,
			func() int64 { return int64(state.CXStructMng.CXStructCreate()) },
			func(gid int64) any {
				if object := state.CXStructMng.CXStructFind(CXStructGid(gid)); object != nil {
					return object
				}
				return nil
			},
			func(gid int64) bool { return state.CXStructMng.CXStructRemove(CXStructGid(gid)) },
			func(generation uint32, index uint32) int64 {
				state.CXStructMng.CXStructMngGids[index] = CXStructGidMake(generation, index)
				return int64(state.CXStructMng.CXStructMngGids[index])
			},
		},
		{
			"CXExpression", CXExpressionGidTypeNumber,
			func() int64 { return int64(state.CXExpressionMng.CXExpressionCreate()) },
			func(gid int64) any {
				if object := state.CXExpressionMng.CXExpressionFind(CXExpressionGid(gid)); object != nil {
					return object
				}
				return nil
			},
			func(gid int64) bool { return state.CXExpressionMng.CXExpressionRemove(CXExpressionGid(gid)) },
			func(generation uint32, index uint32) int64 {
				state.CXExpressionMng.CXExpressionMngGids[index] = CXExpressionGidMake(generation, index)
				return int64(state.CXExpressionMng.CXExpressionMngGids[index])
			},
		},
		{
			"CXAtomicOperator", CXAtomicOperatorGidTypeNumber,
			func() int64 { return int64(state.CXAtomicOperatorMng.CXAtomicOperatorCreate()) },
			func(gid int64) any {
				if object := state.CXAtomicOperatorMng.CXAtomicOperatorFind(CXAtomicOperatorGid(gid)); object != nil {
					return object
				}
				return nil
			},
			func(gid int64) bool {
				return state.CXAtomicOperatorMng.CXAtomicOperatorRemove(CXAtomicOperatorGid(gid))
			},
			func(generation uint32, index uint32) int64 {
				state.CXAtomicOperatorMng.CXAtomicOperatorMngGids[index] = CXAtomicOperatorGidMake(generation, index)
				return int64(state.CXAtomicOperatorMng.CXAtomicOperatorMngGids[index])
			},
		},
		{
			"CXLine", CXLineGidTypeNumber,
			func() int64 { return int64(state.CXLineMng.CXLineCreate()) },
			func(gid int64) any {
				if object := state.CXLineMng.CXLineFind(CXLineGid(gid)); object != nil {
					return object
				}
				return nil
			},
			func(gid int64) bool { return state.CXLineMng.CXLineRemove(CXLineGid(gid)) },
			func(generation uint32, index uint32) int64 {
				state.CXLineMng.CXLineMngGids[index] = CXLineGidMake(generation, index)
				return int64(state.CXLineMng.CXLineMngGids[index])
			},
		},
		{
			"CXArgument", CXArgumentGidTypeNumber,
			func() int64 { return int64(state.CXArgumentMng.CXArgumentCreate()) },
			func(gid int64) any {
				if object := state.CXArgumentMng.CXArgumentFind(CXArgumentGid(gid)); object != nil {
					return object
				}
				return nil
			},
			func(gid int64) bool { return state.CXArgumentMng.CXArgumentRemove(CXArgumentGid(gid)) },
			func(generation uint32, index uint32) int64 {
				state.CXArgumentMng.CXArgumentMngGids[index] = CXArgumentGidMake(generation, index)
				return int64(state.CXArgumentMng.CXArgumentMngGids[index])
			},
		},
		{
			"CXArgumentDebug", CXArgumentDebugGidTypeNumber,
			func() int64 { return int64(state.CXArgumentDebugMng.CXArgumentDebugCreate()) },
			func(gid int64) any {
				if object := state.CXArgumentDebugMng.CXArgumentDebugFind(CXArgumentDebugGid(gid)); object != nil {
					return object
				}
				return nil
			},
			func(gid int64) bool { return state.CXArgumentDebugMng.CXArgumentDebugRemove(CXArgumentDebugGid(gid)) },
			func(generation uint32, index uint32) int64 {
				state.CXArgumentDebugMng.CXArgumentDebugMngGids[index] = CXArgumentDebugGidMake(generation, index)
				return int64(state.CXArgumentDebugMng.CXArgumentDebugMngGids[index])
			},
		},
		{
			"CXTypeSignature", CXTypeSignatureGidTypeNumber,
			func() int64 { return int64(state.CXTypeSignatureMng.CXTypeSignatureCreate()) },
			func(gid int64) any {
				if object := state.CXTypeSignatureMng.CXTypeSignatureFind(CXTypeSignatureGid(gid)); object != nil {
					return object
				}
				return nil
			},
			func(gid int64) bool { return state.CXTypeSignatureMng.CXTypeSignatureRemove(CXTypeSignatureGid(gid)) },
			func(generation uint32, index uint32) int64 {
				state.CXTypeSignatureMng.CXTypeSignatureMngGids[index] = CXTypeSignatureGidMake(generation, index)
				return int64(state.CXTypeSignatureMng.CXTypeSignatureMngGids[index])
			},
		},
		{
			"CXTypeSignatureArray", CXTypeSignatureArrayGidTypeNumber,
			func() int64 { return int64(state.CXTypeSignatureArrayMng.CXTypeSignatureArrayCreate()) },
			func(gid int64) any {
				if object := state.CXTypeSignatureArrayMng.CXTypeSignatureArrayFind(CXTypeSignatureArrayGid(gid)); object != nil {
					return object
				}
				return nil
			},
			func(gid int64) bool {
				return state.CXTypeSignatureArrayMng.CXTypeSignatureArrayRemove(CXTypeSignatureArrayGid(gid))
			},
			func(generation uint32, index uint32) int64 {
				state.CXTypeSignatureArrayMng.CXTypeSignatureArrayMngGids[index] = CXTypeSignatureArrayGidMake(generation, index)
				return int64(state.CXTypeSignatureArrayMng.CXTypeSignatureArrayMngGids[index])
			},
		},
		{
			"CXTypeSignatureStruct", CXTypeSignatureStructGidTypeNumber,
			func() int64 { return int64(state.CXTypeSignatureStructMng.CXTypeSignatureStructCreate()) },
			func(gid int64) any {
				if object := state.CXTypeSignatureStructMng.CXTypeSignatureStructFind(CXTypeSignatureStructGid(gid)); object != nil {
					return object
				}
				return nil
			},
			func(gid int64) bool {
				return state.CXTypeSignatureStructMng.CXTypeSignatureStructRemove(CXTypeSignatureStructGid(gid))
			},
			func(generation uint32, index uint32) int64 {
				state.CXTypeSignatureStructMng.CXTypeSignatureStructMngGids[index] = CXTypeSignatureStructGidMake(generation, index)
				return int64(state.CXTypeSignatureStructMng.CXTypeSignatureStructMngGids[index])
			},
		},
		{
			"CXCall", CXCallGidTypeNumber,
			func() int64 { return int64(state.CXCallMng.CXCallCreate()) },
			func(gid int64) any {
				if object := state.CXCallMng.CXCallFind(CXCallGid(gid)); object != nil {
					return object
				}
				return nil
			},
			func(gid int64) bool { return state.CXCallMng.CXCallRemove(CXCallGid(gid)) },
			func(generation uint32, index uint32) int64 {
				state.CXCallMng.CXCallMngGids[index] = CXCallGidMake(generation, index)
				return int64(state.CXCallMng.CXCallMngGids[index])
			},
		},
	}
}

// managerTestsRun runs check for every manager of docs/ObjectModel.md.
func managerTestsRun(t *testing.T, check func(t *testing.T, manager managerTest)) {
	for _, manager := range managerTestsMake() {
		t.Run(string(manager.objectTypeName), func(t *testing.T) { check(t, manager) })
	}
}

func TestFunctionalManagerGidBits(t *testing.T) {
	managerTestsRun(t, func(t *testing.T, manager managerTest) {
		for index := range int64(3) {
			if gid := manager.create(); gid != int64(manager.typeNumber)<<56|1<<32|index {
				t.Errorf("object %d has gid %#x", index, gid)
			}
		}
	})
}

func TestFunctionalManagerObjectNeverMoves(t *testing.T) {
	managerTestsRun(t, func(t *testing.T, manager managerTest) {
		gid := manager.create()
		object := manager.find(gid)
		for range 1000 {
			manager.create()
		}
		if object == nil || manager.find(gid) != object {
			t.Error("the object moved")
		}
	})
}

func TestFunctionalManagerGidWithoutObject(t *testing.T) {
	managerTestsRun(t, func(t *testing.T, manager managerTest) {
		gid := manager.create()
		for _, other := range []int64{0, -1, gid ^ 1<<56, gid + 1, gid + 1<<32, gid - 1<<32} {
			if manager.find(other) != nil || manager.remove(other) {
				t.Errorf("gid %#x names an object", other)
			}
		}
		if manager.find(gid) == nil {
			t.Error("the object is gone")
		}
	})
}

func TestFunctionalManagerRemovedGidNamesNoObject(t *testing.T) {
	managerTestsRun(t, func(t *testing.T, manager managerTest) {
		first, second := manager.create(), manager.create()
		if !manager.remove(first) || !manager.remove(second) || manager.remove(first) {
			t.Fatal("each object can be removed once")
		}
		if manager.find(second+1<<32) != nil {
			t.Error("the gid of the next object names one before Create")
		}
		if third, fourth := manager.create(), manager.create(); third != second+1<<32 || fourth != first+1<<32 {
			t.Errorf("the new gids are %#x and %#x, the place removed last comes first", third, fourth)
		}
		if manager.find(first) != nil || manager.find(second) != nil {
			t.Error("a removed gid names a new object")
		}
	})
}

func TestFunctionalManagerGenerationLast(t *testing.T) {
	managerTestsRun(t, func(t *testing.T, manager managerTest) {
		manager.create()
		gid := manager.generationSet(CXProgramGidGenerationLast-1, 0)
		if !manager.remove(gid) || manager.find(gid) != nil || manager.find(gid+1<<32) != nil {
			t.Error("the object is not removed")
		}
		if next := manager.create(); uint32(next) != 1 {
			t.Errorf("gid %#x uses a place whose generations are used up", next)
		}
	})
}
