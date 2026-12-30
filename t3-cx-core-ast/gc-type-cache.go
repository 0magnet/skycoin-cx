package ast

import (
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	gc "github.com/skycoin/skycoin-cx/t2-cx-core-gc"
)

// GCTypeCache holds the GCTypes of a program, built at its first collection.
type GCTypeCache struct {
	// GCTypeCacheStructs is the Type of each struct, nil for one that holds
	// no references.
	GCTypeCacheStructs map[*CXStruct]*gc.ReferenceLayout
	// GCTypeCacheFrames are the roots of the frame of each function.
	GCTypeCacheFrames map[*CXFunction]*GCFrameRoots
	// GCTypeCacheGlobals are the roots of the globals, built from
	// GCTypeCacheGlobalCount globals.
	GCTypeCacheGlobals     []gc.CollectionRoot
	GCTypeCacheGlobalCount int
	// GCTypeCacheStrType is the Type of a str.
	GCTypeCacheStrType *gc.ReferenceLayout
	// GCTypeCacheFunctions is the number of functions whose roots
	// GarbageCollectorPrepare built.
	GCTypeCacheFunctions int
}

// gcBaseType returns the Type of a struct or basic value.
func (cache *GCTypeCache) gcBaseType(prgrm *CXProgram, typ valuetypes.CxTypeCode, strct *CXStruct) *gc.ReferenceLayout {
	if strct == nil {
		if typ == valuetypes.CxTypeCodeText {
			return cache.GCTypeCacheStrType
		}
		return nil
	}
	if t, found := cache.GCTypeCacheStructs[strct]; found {
		return t
	}
	// A pointer or slice back to strct takes t before its fields are known.
	t := &gc.ReferenceLayout{ReferenceLayoutTypeKind: gc.ReferenceLayoutTypeKindStruct}
	cache.GCTypeCacheStructs[strct] = t
	for fieldIndex, fieldIdx := range strct.Fields {
		specs, typ, fieldStruct, lengths := SignatureGCDeclaration(prgrm, prgrm.CXTypeSignatureFromArrayGet(fieldIdx))
		if field := GCTypeOf(prgrm, specs, typ, fieldStruct, lengths); field != nil {
			t.ReferenceLayoutFields = append(t.ReferenceLayoutFields, gc.ReferenceLayoutField{ReferenceLayoutFieldOffset: StructFieldOffset(prgrm, strct, fieldIndex), ReferenceLayoutFieldType: field})
		}
	}
	if len(t.ReferenceLayoutFields) == 0 {
		cache.GCTypeCacheStructs[strct] = nil
		return nil
	}
	return t
}
