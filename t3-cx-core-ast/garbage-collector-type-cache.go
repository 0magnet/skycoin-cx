package ast

import (
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	gc "github.com/skycoin/skycoin-cx/t2-cx-core-gc"
)

// gcTypeCache returns the GCTypeCache of prgrm.
func gcTypeCache(prgrm *CXProgram) *GCTypeCache {
	if prgrm.Heap.Types == nil {
		prgrm.Heap.Types = &GCTypeCache{
			GCTypeCacheStructs: map[*CXStruct]*gc.ReferenceLayout{},
			GCTypeCacheFrames:  map[*CXFunction]*GCFrameRoots{},
			GCTypeCacheStrType: &gc.ReferenceLayout{ReferenceLayoutTypeKind: gc.ReferenceLayoutTypeKindText},
		}
	}
	return prgrm.Heap.Types
}

// CXArgumentGCDeclaration returns the declared type of the variable arg
// names, without the dereferences and indexing of an expression.
func CXArgumentGCDeclaration(arg *CXArgument) ([]int, valuetypes.CxTypeCode, *CXStruct, []valuetypes.CxMemoryAddress) {
	specs := arg.DeclarationSpecifiers
	for i, spec := range specs {
		if spec == opcodetable.DeclarationDeref || spec == opcodetable.DeclarationIndexing {
			specs = append([]int(nil), specs[:i]...)
			for _, spec := range arg.DeclarationSpecifiers[i+1:] {
				if spec != opcodetable.DeclarationDeref && spec != opcodetable.DeclarationIndexing {
					specs = append(specs, spec)
				}
			}
			break
		}
	}
	typ := arg.Type
	if typ == valuetypes.CxTypeCodePointer {
		typ = arg.PointerTargetType
	}
	return specs, typ, arg.StructType, arg.Lengths
}

// SignatureGCDeclaration returns the declared type of the value sig names.
func SignatureGCDeclaration(prgrm *CXProgram, sig *CXTypeSignature) ([]int, valuetypes.CxTypeCode, *CXStruct, []valuetypes.CxMemoryAddress) {
	array := func(specs []int) ([]int, valuetypes.CxTypeCode, []valuetypes.CxMemoryAddress) {
		details := prgrm.CXTypeSignatureArrayFromArrayGet(sig.Meta)
		for range details.Lengths {
			specs = append(specs, opcodetable.DeclarationArray)
		}
		return specs, valuetypes.CxTypeCode(details.Meta), details.Lengths
	}
	switch sig.Type {
	case TypeCXArgumentDeprecate:
		return CXArgumentGCDeclaration(prgrm.CXArgGet(CXArgumentIndex(sig.Meta)))
	case TypeAtomic:
		return []int{opcodetable.DeclarationBasic}, valuetypes.CxTypeCode(sig.Meta), nil, nil
	case TypePointerAtomic:
		return []int{opcodetable.DeclarationBasic, opcodetable.DeclarationPointer}, valuetypes.CxTypeCode(sig.Meta), nil, nil
	case TypeArrayAtomic:
		specs, typ, lengths := array([]int{opcodetable.DeclarationBasic})
		return specs, typ, nil, lengths
	case TypePointerArrayAtomic:
		specs, typ, lengths := array([]int{opcodetable.DeclarationBasic})
		return append(specs, opcodetable.DeclarationPointer), typ, nil, lengths
	case TypeSliceAtomic, TypePointerSliceAtomic:
		// A slice atomic has one length per slice level, as [][]i32 has two.
		details := prgrm.CXTypeSignatureArrayFromArrayGet(sig.Meta)
		specs := []int{opcodetable.DeclarationBasic}
		for range max(len(details.Lengths), 1) {
			specs = append(specs, opcodetable.DeclarationSlice)
		}
		if sig.Type == TypePointerSliceAtomic {
			specs = append(specs, opcodetable.DeclarationPointer)
		}
		return specs, valuetypes.CxTypeCode(details.Meta), nil, details.Lengths
	case TypeStruct:
		return []int{opcodetable.DeclarationStruct}, valuetypes.CxTypeCodeStruct, sig.StructTypeGet(prgrm), nil
	case TypePointerStruct:
		return []int{opcodetable.DeclarationStruct, opcodetable.DeclarationPointer}, valuetypes.CxTypeCodeStruct, sig.StructTypeGet(prgrm), nil
	}
	return nil, valuetypes.CxTypeCodeUndefined, nil, nil
}

// GCTypeOf returns the Type of a value of declaration specifiers specs,
// innermost first, base type typ or struct strct, and the lengths of its
// arrays and slices, outermost first. A slice may or may not have a length.
func GCTypeOf(prgrm *CXProgram, specs []int, typ valuetypes.CxTypeCode, strct *CXStruct, lengths []valuetypes.CxMemoryAddress) *gc.ReferenceLayout {
	cache := gcTypeCache(prgrm)
	if len(specs) == 0 {
		return cache.gcBaseType(prgrm, typ, strct)
	}
	inner := specs[:len(specs)-1]
	switch specs[len(specs)-1] {
	case opcodetable.DeclarationPointer:
		return gcTypeAdd(prgrm, &gc.ReferenceLayout{ReferenceLayoutTypeKind: gc.ReferenceLayoutTypeKindPointer, ReferenceLayoutElement: GCTypeOf(prgrm, inner, typ, strct, lengths)})
	case opcodetable.DeclarationSlice:
		if len(lengths) > gcArrayCount(inner) {
			lengths = lengths[1:]
		}
		// The element size of a slice without references is for the heap
		// check of a loaded program, see deserializeHeapCheck.
		slice := &gc.ReferenceLayout{ReferenceLayoutTypeKind: gc.ReferenceLayoutTypeKindSlice, ReferenceLayoutElement: GCTypeOf(prgrm, inner, typ, strct, lengths)}
		slice.ReferenceLayoutElementSizeBytes = gcValueSize(prgrm, inner, typ, strct, lengths)
		return gcTypeAdd(prgrm, slice)
	case opcodetable.DeclarationArray:
		if len(lengths) == 0 || lengths[0] == 0 {
			return nil
		}
		elem := GCTypeOf(prgrm, inner, typ, strct, lengths[1:])
		if elem == nil {
			return nil
		}
		return &gc.ReferenceLayout{ReferenceLayoutTypeKind: gc.ReferenceLayoutTypeKindArray, ReferenceLayoutElement: elem, ReferenceLayoutElementCount: lengths[0], ReferenceLayoutElementSizeBytes: gcValueSize(prgrm, inner, typ, strct, lengths[1:])}
	case opcodetable.DeclarationBasic, opcodetable.DeclarationStruct:
		return cache.gcBaseType(prgrm, typ, strct)
	}
	return nil
}

// gcArrayCount returns how many arrays specs has.
func gcArrayCount(specs []int) int {
	var count int
	for _, spec := range specs {
		if spec == opcodetable.DeclarationArray {
			count++
		}
	}
	return count
}

// gcValueSize returns the size of a value, as GCTypeOf reads its type.
func gcValueSize(prgrm *CXProgram, specs []int, typ valuetypes.CxTypeCode, strct *CXStruct, lengths []valuetypes.CxMemoryAddress) valuetypes.CxMemoryAddress {
	if len(specs) == 0 {
		specs = []int{opcodetable.DeclarationBasic}
	}
	switch specs[len(specs)-1] {
	case opcodetable.DeclarationPointer, opcodetable.DeclarationSlice:
		return valuetypes.PointerSizeBytes
	case opcodetable.DeclarationArray:
		if len(lengths) == 0 {
			return 0
		}
		return lengths[0] * gcValueSize(prgrm, specs[:len(specs)-1], typ, strct, lengths[1:])
	}
	if strct != nil {
		return strct.StructSizeGet(prgrm)
	}
	return typ.CxTypeCodeSizeInBytesReadFof()
}

// gcFrameRoots returns the roots of the frame of fn. GarbageCollectorPrepare
// builds them before the run, so a collection builds them only for a
// function the affordance opcodes changed, a boundary.
func gcFrameRoots(prgrm *CXProgram, fn *CXFunction) []gc.CollectionRoot {
	cache := gcTypeCache(prgrm)
	count := len(fn.ListOfSlots) + len(fn.ListOfPointers)
	if frame := cache.GCTypeCacheFrames[fn]; frame != nil && frame.GCFrameRootsCount == count {
		return frame.GCFrameRootsRoots
	}
	frame := &GCFrameRoots{GCFrameRootsCount: count}
	add := func(offset, inner valuetypes.CxMemoryAddress, t *gc.ReferenceLayout) {
		if t != nil {
			frame.GCFrameRootsRoots = append(frame.GCFrameRootsRoots, gc.CollectionRoot{CollectionRootOffset: offset, CollectionRootInner: inner, CollectionRootType: t})
		}
	}
	for _, slot := range fn.ListOfSlots {
		add(slot.CXFunctionSlotOffset, 0, GCTypeOf(prgrm, slot.CXFunctionSlotSpecifiers, slot.CXFunctionSlotType, slot.CXFunctionSlotStruct, slot.CXFunctionSlotLengths))
	}
	for _, ptr := range fn.ListOfPointers {
		switch {
		case ptr.PointerTyped():
			specs, typ, strct, lengths := CXArgumentGCDeclaration(ptr)
			add(ptr.Offset, 0, GCTypeOf(prgrm, specs, typ, strct, lengths))
		case len(ptr.Fields) == 1:
			// A pointer field of a struct local, as s.p.
			fld := prgrm.CXArgFromArrayGet(ptr.Fields[0])
			if fld.PointerTyped() {
				specs, typ, strct, lengths := CXArgumentGCDeclaration(fld)
				add(ptr.Offset, fld.Offset, GCTypeOf(prgrm, specs, typ, strct, lengths))
			}
		}
	}
	cache.GCTypeCacheFrames[fn] = frame
	return frame.GCFrameRootsRoots
}

// gcGlobalRoots returns the roots of the globals of prgrm, at their
// addresses. GarbageCollectorPrepare builds them before the run.
func gcGlobalRoots(prgrm *CXProgram) []gc.CollectionRoot {
	cache := gcTypeCache(prgrm)
	var count int
	for _, pkgIdx := range prgrm.Packages {
		pkg, err := prgrm.PackageFromArrayGet(pkgIdx)
		if err != nil {
			prgrm.RunInvariantErrorReport(err)
		}
		count += len(pkg.Globals.Fields)
	}
	if count == cache.GCTypeCacheGlobalCount && cache.GCTypeCacheGlobals != nil {
		return cache.GCTypeCacheGlobals
	}
	roots := []gc.CollectionRoot{}
	for _, pkgIdx := range prgrm.Packages {
		pkg, err := prgrm.PackageFromArrayGet(pkgIdx)
		if err != nil {
			prgrm.RunInvariantErrorReport(err)
		}
		for _, glblFldIdx := range pkg.Globals.Fields {
			sig := prgrm.CXTypeSignatureFromArrayGet(glblFldIdx)
			offset := sig.Offset
			if sig.Type == TypeCXArgumentDeprecate {
				offset = prgrm.CXArgGet(CXArgumentIndex(sig.Meta)).Offset
			}
			specs, typ, strct, lengths := SignatureGCDeclaration(prgrm, sig)
			if t := GCTypeOf(prgrm, specs, typ, strct, lengths); t != nil {
				roots = append(roots, gc.CollectionRoot{CollectionRootOffset: offset, CollectionRootType: t})
			}
		}
	}
	cache.GCTypeCacheGlobals, cache.GCTypeCacheGlobalCount = roots, count
	return roots
}

// gcTypeAdd gives the pointer or slice type t its index in the collector
// scratch when it refers to anything, and returns it.
func gcTypeAdd(prgrm *CXProgram, t *gc.ReferenceLayout) *gc.ReferenceLayout {
	if t.ReferenceLayoutElement != nil {
		gc.CollectionScratchMemoryTypeAddFon(&prgrm.Heap.Collector, t)
	}
	return t
}
