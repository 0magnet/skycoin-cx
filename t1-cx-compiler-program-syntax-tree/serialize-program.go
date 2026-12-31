package ast

import (
	"bytes"
	"encoding/binary"
	"sort"

	output "github.com/skycoin/skycoin-cx/t0-cx-runtime-program-output-writer"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	stringpool "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-names-stored-once"
)

// A serialized program is a snapshot of the arenas and managers of a
// compiled program, so that a deserialized program lowers and runs as the
// original does. The layout is in "Serialized form" in docs/IR.md.

// CXProgramSerialize translates cx program to slice of bytes that we can save.
// These slice of bytes can then be deserialize in the future and
// be translated back to cx program.
// includeMemory stores the program memory, without which a deserialized
// program gets zeroed memory of the same size. A nil codec leaves the bytes
// uncompressed. A non-nil codec must be initialized, and the bytes then
// include the memory and are compressed.
func CXProgramSerialize(prgrm *CXProgram, includeMemory bool, codec SerializeCodec) ([]byte, error) {
	b, _, err := encodeCXProgram(prgrm, includeMemory || codec != nil)
	if err != nil || codec == nil {
		return b, err
	}
	return compressCopy(codec, b)
}

// SerializedSizesOf returns the byte size of each part of the uncompressed
// serialized program. wholeMemory gives the sizes of the bytes that
// compressed serialization compresses.
func SerializedSizesOf(prgrm *CXProgram, includeMemory, wholeMemory bool) (SerializedSizes, error) {
	_, sizes, err := encodeCXProgram(prgrm, includeMemory || wholeMemory)
	return sizes, err
}

// Deserialize deserializes a serialized CX program back to its golang struct representation.
// A nil codec reads b as uncompressed. A non-nil codec must be initialized.
// The program's CompileErrorPrint is left nil for the caller to set.
// OBJMODEL: state.CXProgramMng.CXProgramCreate(), phase 4 #371.
// Now a constructor, site S0461.
func Deserialize(b []byte, codec SerializeCodec) (*CXProgram, error) {
	if codec != nil {
		var err error
		if b, err = decompressCopy(codec, b); err != nil {
			return nil, err
		}
	}
	if err := SerializedHeaderCheck(b); err != nil {
		return nil, err
	}
	decoder := serializeDecoder{serializeDecoderBytes: b, serializeDecoderPosition: serializeHeaderSizeBytes}
	// OBJMODEL: state.CXProgramMng.CXProgramCreate(), phase 4 #371.
	// Now a heap literal, site S0462.
	prgrm := &CXProgram{CxIrState: &CxIrState{}}
	prgrm.CxIrState.CxIrStateInit()
	prgrm.Version = int64(binary.LittleEndian.Uint64(b[len(serializeMagic)+8:]))
	var calls []serializeCallReference
	decoder.serializeDecoderSection(serializeNameSectionProgram, func(section *serializeDecoder) { calls = deserializeProgramFields(prgrm, section) })
	decoder.serializeDecoderSection(serializeNameSectionStrings, func(section *serializeDecoder) { deserializeStrings(prgrm, section) })
	decoder.serializeDecoderSection(serializeNameSectionPackages, func(section *serializeDecoder) { deserializePackages(prgrm, section) })
	decoder.serializeDecoderSection(serializeNameSectionStructs, func(section *serializeDecoder) { deserializeStructs(prgrm, section) })
	decoder.serializeDecoderSection(serializeNameSectionFunctions, func(section *serializeDecoder) { deserializeFunctions(prgrm, section) })
	decoder.serializeDecoderSection(serializeNameSectionExpressions, func(section *serializeDecoder) { deserializeExpressions(prgrm, section) })
	decoder.serializeDecoderSection(serializeNameSectionArguments, func(section *serializeDecoder) { deserializeArguments(prgrm, section) })
	decoder.serializeDecoderSection(serializeNameSectionTypeSignatures, func(section *serializeDecoder) { deserializeTypeSignatures(prgrm, section) })
	decoder.serializeDecoderSection(serializeNameSectionMemory, func(section *serializeDecoder) { deserializeMemory(prgrm, section) })
	if decoder.serializeDecoderError == nil && decoder.serializeDecoderRemaining() != 0 {
		decoder.serializeDecoderFailWith(serializeFailureTrailing, decoder.serializeDecoderRemaining())
	}
	deserializeCallStack(prgrm, &decoder, calls)
	if decoder.serializeDecoderError == nil {
		deserializeReferencesCheck(prgrm, &decoder)
	}
	if decoder.serializeDecoderError == nil {
		deserializeHeapCheck(prgrm, &decoder)
	}
	if decoder.serializeDecoderError != nil {
		return nil, decoder.serializeDecoderError
	}
	return prgrm, nil
}

// SerializedHeaderCheck returns nil when b starts with the header of a
// program this cx can load: the magic, this format version, this pointer size
// and this language version. Otherwise it says which one differs.
func SerializedHeaderCheck(b []byte) error {
	if len(b) < serializeHeaderSizeBytes || !bytes.Equal(b[:len(serializeMagic)], serializeMagicBytes[:]) {
		return serializeHeaderError{serializeFailureHeaderMagic, nil}
	}
	position := len(serializeMagic)
	if format := binary.LittleEndian.Uint32(b[position:]); format != serializeFormatVersion {
		return serializeHeaderError{serializeFailureHeaderFormat, []interface{}{format, serializeFormatVersion}}
	}
	if pointerSizeBytes := binary.LittleEndian.Uint32(b[position+4:]); pointerSizeBytes != uint32(valuetypes.PointerSizeBytes) {
		return serializeHeaderError{serializeFailureHeaderPointerSize, []interface{}{pointerSizeBytes, valuetypes.PointerSizeBytes}}
	}
	if version := int64(binary.LittleEndian.Uint64(b[position+8:])); version != opcodetable.LanguageVersionCurrent {
		return serializeHeaderError{serializeFailureHeaderLanguageVersion, []interface{}{version, opcodetable.LanguageVersionCurrent}}
	}
	return nil
}

// encodeCXProgram serializes prgrm without compression and returns the size
// of each part.
func encodeCXProgram(prgrm *CXProgram, includeMemory bool) ([]byte, SerializedSizes, error) {
	var sizes SerializedSizes
	if err := serializeUnusedManagersCheck(prgrm.CxIrState); err != nil {
		return nil, sizes, err
	}
	encoder := serializeEncoder{serializeEncoderBytes: make([]byte, 0, 4096)}
	encoder.serializeEncoderBytes = append(encoder.serializeEncoderBytes, serializeMagic...)
	encoder.serializeEncoderBytes = binary.LittleEndian.AppendUint32(encoder.serializeEncoderBytes, serializeFormatVersion)
	encoder.serializeEncoderBytes = binary.LittleEndian.AppendUint32(encoder.serializeEncoderBytes, uint32(valuetypes.PointerSizeBytes))
	encoder.serializeEncoderBytes = binary.LittleEndian.AppendUint64(encoder.serializeEncoderBytes, uint64(prgrm.Version))
	sizes.Header = len(encoder.serializeEncoderBytes)

	sections := []struct {
		size *int
		body func(section *serializeEncoder) error
	}{
		{&sizes.Program, func(section *serializeEncoder) error { return serializeProgramFields(prgrm, section) }},
		{&sizes.Strings, func(section *serializeEncoder) error { serializeStrings(prgrm, section); return nil }},
		{&sizes.Packages, func(section *serializeEncoder) error { return serializePackages(prgrm, section) }},
		{&sizes.Structs, func(section *serializeEncoder) error { serializeStructs(prgrm, section); return nil }},
		{&sizes.Functions, func(section *serializeEncoder) error { return serializeFunctions(prgrm, section) }},
		{&sizes.Expressions, func(section *serializeEncoder) error { return serializeExpressions(prgrm, section) }},
		{&sizes.Arguments, func(section *serializeEncoder) error { return serializeArguments(prgrm, section) }},
		{&sizes.TypeSignatures, func(section *serializeEncoder) error { return serializeTypeSignatures(prgrm, section) }},
		{&sizes.Memory, func(section *serializeEncoder) error { serializeMemory(prgrm, section, includeMemory); return nil }},
	}
	for _, section := range sections {
		before := len(encoder.serializeEncoderBytes)
		if err := encoder.serializeEncoderSection(section.body); err != nil {
			return nil, sizes, err
		}
		*section.size = len(encoder.serializeEncoderBytes) - before
	}
	return encoder.serializeEncoderBytes, sizes, nil
}

// serializeUnusedManagersCheck fails when a manager that no compile stage
// fills yet holds an object, since the serialized form does not carry it.
func serializeUnusedManagersCheck(state *CxIrState) error {
	unused := []struct {
		objectTypeName valuetypes.CXTypeName
		used           bool
	}{
		{"CXProgram", len(state.CXProgramMng.CXProgramMngObjects) != 0},
		{"CXPackage", len(state.CXPackageMng.CXPackageMngObjects) != 0},
		{"CXNativeFunction", len(state.CXNativeFunctionMng.CXNativeFunctionMngObjects) != 0},
		{"CXStruct", len(state.CXStructMng.CXStructMngObjects) != 0},
		{"CXExpression", len(state.CXExpressionMng.CXExpressionMngObjects) != 0},
		{"CXAtomicOperator", len(state.CXAtomicOperatorMng.CXAtomicOperatorMngObjects) != 0},
		{"CXCall", len(state.CXCallMng.CXCallMngObjects) != 0},
	}
	for _, unusedMng := range unused {
		if unusedMng.used {
			return serializeUnusedMngError{unusedMng.objectTypeName}
		}
	}
	return nil
}

// compressCopy compresses b with codec and copies the result out of the
// codec's buffer.
func compressCopy(codec SerializeCodec, b []byte) ([]byte, error) {
	out, err := codec.SerializedBytesCompressFon(b)
	if err != nil {
		return nil, err
	}
	return append([]byte(nil), out...), nil
}

// decompressCopy decompresses b with codec and copies the result out of the
// codec's buffer.
func decompressCopy(codec SerializeCodec, b []byte) ([]byte, error) {
	out, err := codec.SerializedBytesDecompressFon(b)
	if err != nil {
		return nil, err
	}
	return append([]byte(nil), out...), nil
}

// ----------------------------------------------------------------
//                     References between objects

// serializeStructReference returns the index in prgrm.CXStructs of the struct
// a pointer field names, or -1 for nil.
func serializeStructReference(prgrm *CXProgram, strct *CXStruct) (int64, error) {
	if strct == nil {
		return -1, nil
	}
	if strct.Index >= 0 && strct.Index < len(prgrm.CXStructs) {
		arena := &prgrm.CXStructs[strct.Index]
		if arena == strct || arena.NameGid == strct.NameGid && arena.Package == strct.Package {
			return int64(strct.Index), nil
		}
	}
	return 0, serializeStructMissingError{prgrm.CXProgramNameBytes(strct.NameGid)}
}

func deserializeStructReference(prgrm *CXProgram, decoder *serializeDecoder) *CXStruct {
	index := decoder.serializeDecoderIntRange(-1, int64(len(prgrm.CXStructs))-1, serializeNameStructReference)
	if index < 0 || decoder.serializeDecoderError != nil {
		return nil
	}
	// OBJMODEL: state.CXStructMng.CXStructFind(gid), phase 5 #337.
	// Now a pointer into an arena, as compiled programs hold it.
	return &prgrm.CXStructs[index]
}

// serializeOwnedStruct writes a struct that a function, an operator or a
// package owns through a pointer, such as its inputs or globals.
func serializeOwnedStruct(encoder *serializeEncoder, strct *CXStruct) {
	encoder.serializeEncoderBool(strct != nil)
	if strct != nil {
		serializeStruct(encoder, strct)
	}
}

func deserializeOwnedStruct(decoder *serializeDecoder) *CXStruct {
	if !decoder.serializeDecoderBool() {
		return nil
	}
	// OBJMODEL: state.CXStructMng.CXStructCreate(), phase 4 #336.
	// Now a heap literal, as compiled programs hold it.
	strct := &CXStruct{}
	deserializeStruct(decoder, strct)
	return strct
}

func serializeStruct(encoder *serializeEncoder, strct *CXStruct) {
	encoder.serializeEncoderInt(int64(strct.Index))
	encoder.serializeEncoderInt(int64(strct.NameGid))
	encoder.serializeEncoderInt(int64(strct.Package))
	encoder.serializeEncoderLength(len(strct.Fields), strct.Fields == nil)
	for _, field := range strct.Fields {
		encoder.serializeEncoderInt(int64(field))
	}
	encoder.serializeEncoderInt(int64(strct.FileName))
	encoder.serializeEncoderInt(int64(strct.FileLine))
	encoder.serializeEncoderInt(int64(strct.FileColumn))
}

func deserializeStruct(decoder *serializeDecoder, strct *CXStruct) {
	strct.Index = decoder.serializeDecoderIntValue()
	strct.NameGid = stringpool.StringGid(decoder.serializeDecoderInt())
	strct.Package = CXPackageIndex(decoder.serializeDecoderIntValue())
	if elementCount := decoder.serializeDecoderLength(1); elementCount >= 0 {
		strct.Fields = make([]CXTypeSignatureIndex, elementCount)
		for i := range strct.Fields {
			strct.Fields[i] = CXTypeSignatureIndex(decoder.serializeDecoderIntValue())
		}
	}
	strct.FileName = SourceFileGid(decoder.serializeDecoderInt())
	strct.FileLine = decoder.serializeDecoderIntValue()
	strct.FileColumn = decoder.serializeDecoderIntValue()
}

func serializeProgramFields(prgrm *CXProgram, encoder *serializeEncoder) error {
	encoder.serializeEncoderPointer(prgrm.Stack.SizeBytes)
	encoder.serializeEncoderPointer(prgrm.Stack.StartsAt)
	encoder.serializeEncoderPointer(prgrm.Stack.Pointer)
	encoder.serializeEncoderPointer(prgrm.Data.SizeBytes)
	encoder.serializeEncoderPointer(prgrm.Data.StartsAt)
	encoder.serializeEncoderPointer(prgrm.Heap.SizeBytes)
	encoder.serializeEncoderPointer(prgrm.Heap.StartsAt)
	encoder.serializeEncoderPointer(prgrm.Heap.Pointer)
	encoder.serializeEncoderPointer(prgrm.Heap.Max)

	names := make([]stringpool.StringGid, 0, len(prgrm.Packages))
	for packageName := range prgrm.Packages {
		names = append(names, packageName)
	}
	sort.Slice(names, func(i, j int) bool { return names[i] < names[j] })
	encoder.serializeEncoderLength(len(names), prgrm.Packages == nil)
	for _, packageName := range names {
		encoder.serializeEncoderInt(int64(packageName))
		encoder.serializeEncoderInt(int64(prgrm.Packages[packageName]))
	}
	encoder.serializeEncoderInt(int64(prgrm.CurrentPackage))

	encoder.serializeEncoderLength(len(prgrm.ProgramInput), prgrm.ProgramInput == nil)
	for _, input := range prgrm.ProgramInput {
		encoder.serializeEncoderInt(int64(input))
	}

	// Only the entries up to the last one in use are written.
	used := 0
	for i, call := range prgrm.ProgramRun.CxIrRunCallStack {
		if call != (CXCall{}) {
			used = i + 1
		}
	}
	encoder.serializeEncoderUint(uint64(len(prgrm.ProgramRun.CxIrRunCallStack)))
	encoder.serializeEncoderPointer(prgrm.ProgramRun.CxIrRunCallStackTop)
	encoder.serializeEncoderUint(uint64(used))
	for _, call := range prgrm.ProgramRun.CxIrRunCallStack[:used] {
		encoder.serializeEncoderInt(int64(call.Function))
		encoder.serializeEncoderInt(int64(call.ExpressionIndex))
		encoder.serializeEncoderPointer(call.FramePointer)
	}
	encoder.serializeEncoderBool(prgrm.ProgramRun.CxIrRunHalted)
	serializeLibraries(encoder, &prgrm.ProgramLibrariesUsed)
	serializeLibraries(encoder, &prgrm.ProgramLibrariesEnabled)
	serializeOpcodeSet(encoder, &prgrm.ProgramOperationsEnabled)
	encoder.serializeEncoderUint(uint64(prgrm.ProgramOutputMode))

	encoder.serializeEncoderLength(len(prgrm.SysInitExpressions), prgrm.SysInitExpressions == nil)
	for i := range prgrm.SysInitExpressions {
		serializeExpression(encoder, &prgrm.SysInitExpressions[i])
	}
	return nil
}

func deserializeProgramFields(prgrm *CXProgram, decoder *serializeDecoder) []serializeCallReference {
	prgrm.Stack.SizeBytes = decoder.serializeDecoderPointer()
	prgrm.Stack.StartsAt = decoder.serializeDecoderPointer()
	prgrm.Stack.Pointer = decoder.serializeDecoderPointer()
	prgrm.Data.SizeBytes = decoder.serializeDecoderPointer()
	prgrm.Data.StartsAt = decoder.serializeDecoderPointer()
	prgrm.Heap.SizeBytes = decoder.serializeDecoderPointer()
	prgrm.Heap.StartsAt = decoder.serializeDecoderPointer()
	prgrm.Heap.Pointer = decoder.serializeDecoderPointer()
	prgrm.Heap.Max = decoder.serializeDecoderPointer()

	if entryCount := decoder.serializeDecoderLength(2); entryCount >= 0 {
		prgrm.Packages = make(map[stringpool.StringGid]CXPackageIndex, entryCount)
		for i := 0; i < entryCount; i++ {
			packageName := stringpool.StringGid(decoder.serializeDecoderInt())
			prgrm.Packages[packageName] = CXPackageIndex(decoder.serializeDecoderIntValue())
		}
	}
	prgrm.CurrentPackage = CXPackageIndex(decoder.serializeDecoderIntValue())

	if elementCount := decoder.serializeDecoderLength(1); elementCount >= 0 {
		prgrm.ProgramInput = make([]CXArgumentIndex, elementCount)
		for i := range prgrm.ProgramInput {
			prgrm.ProgramInput[i] = CXArgumentIndex(decoder.serializeDecoderIntValue())
		}
	}

	callStackFrameCount := decoder.serializeDecoderUint()
	prgrm.ProgramRun.CxIrRunCallStackTop = decoder.serializeDecoderPointer()
	used := decoder.serializeDecoderUint()
	if decoder.serializeDecoderError != nil {
		return nil
	}
	if callStackFrameCount > uint64(opcodetable.CallStackFrameCount) || used > callStackFrameCount || used > uint64(decoder.serializeDecoderRemaining()/3) {
		decoder.serializeDecoderFailWith(serializeFailureCallStack, callStackFrameCount, used)
		return nil
	}
	// OBJMODEL: state.CXCallMng (manager storage) or []CXCallGid, phase 4 #366.
	// Now a slice of objects, as registry.CxAstWithoutPackagesMakeFof makes it.
	prgrm.ProgramRun.CxIrRunCallStack = make([]CXCall, callStackFrameCount)
	calls := make([]serializeCallReference, used)
	for i := range calls {
		calls[i].serializeCallReferenceOperator = decoder.serializeDecoderInt()
		calls[i].serializeCallReferenceLine = decoder.serializeDecoderIntValue()
		calls[i].serializeCallReferenceFramePointer = decoder.serializeDecoderPointer()
	}
	prgrm.ProgramRun.CxIrRunHalted = decoder.serializeDecoderBool()
	deserializeLibraries(decoder, &prgrm.ProgramLibrariesUsed)
	deserializeLibraries(decoder, &prgrm.ProgramLibrariesEnabled)
	deserializeOpcodeSet(decoder, &prgrm.ProgramOperationsEnabled)
	deserializeOutputMode(decoder, &prgrm.ProgramOutputMode)

	if elementCount := decoder.serializeDecoderLength(5); elementCount >= 0 {
		prgrm.SysInitExpressions = make([]CXExpression, elementCount)
		for i := range prgrm.SysInitExpressions {
			deserializeExpression(decoder, &prgrm.SysInitExpressions[i])
		}
	}
	return calls
}

// deserializeCallStack points the call stack entries at their functions,
// which are read after the program section.
func deserializeCallStack(prgrm *CXProgram, decoder *serializeDecoder, calls []serializeCallReference) {
	if decoder.serializeDecoderError != nil {
		return
	}
	for i, call := range calls {
		operator := CXFunctionGid(call.serializeCallReferenceOperator)
		if !serializeFunctionGidValid(prgrm, operator) {
			decoder.serializeDecoderFailWith(serializeFailureCallFunction, i, int64(operator))
			return
		}
		prgrm.ProgramRun.CxIrRunCallStack[i].Function = operator
		prgrm.ProgramRun.CxIrRunCallStack[i].ExpressionIndex = call.serializeCallReferenceLine
		prgrm.ProgramRun.CxIrRunCallStack[i].FramePointer = call.serializeCallReferenceFramePointer
	}
}

// ----------------------------------------------------------------
//                     Strings section

func serializeStrings(prgrm *CXProgram, encoder *serializeEncoder) {
	state := prgrm.CxIrState
	pool := &state.StringPool
	encoder.serializeEncoderUint(uint64(pool.StringPoolLen()))
	for slot := 0; slot < pool.StringPoolLen(); slot++ {
		gid := stringpool.StringGidMake(stringpool.StringGidGenerationFirst, uint32(slot))
		encoder.serializeEncoderByteSlice(pool.StringPoolBytes(gid))
	}
	encoder.serializeEncoderBool(pool.StringPoolFrozen)
	encoder.serializeEncoderInt(int64(state.CxIrStateNameMain))
	encoder.serializeEncoderInt(int64(state.CxIrStateNameSysInit))
	encoder.serializeEncoderInt(int64(state.CxIrStateNameOsArgs))
	encoder.serializeEncoderInt(int64(state.CxIrStateNameOs))
	encoder.serializeEncoderUint(uint64(len(state.SourceFileMng.SourceFileMngPaths)))
	for _, path := range state.SourceFileMng.SourceFileMngPaths {
		encoder.serializeEncoderInt(int64(path))
	}
}

// deserializeStrings interns the strings in their slot order, which gives
// every string the Gid it had.
func deserializeStrings(prgrm *CXProgram, decoder *serializeDecoder) {
	state := prgrm.CxIrState
	count := decoder.serializeDecoderUint()
	if decoder.serializeDecoderError != nil {
		return
	}
	if count > uint64(decoder.serializeDecoderRemaining()) {
		decoder.serializeDecoderFail(errSerializeTruncated)
		return
	}
	state.StringPool.StringPoolInit(max(int(count), 1024), max(decoder.serializeDecoderRemaining(), 16384))
	for slot := uint64(0); slot < count && decoder.serializeDecoderError == nil; slot++ {
		text := decoder.serializeDecoderByteSlice()
		if decoder.serializeDecoderError != nil {
			return
		}
		if _, found := state.StringPool.StringPoolFind(text); found {
			decoder.serializeDecoderFailWith(serializeFailureStringRepeat, slot)
			return
		}
		if _, room := state.StringPool.StringPoolInternBounded(text); !room {
			decoder.serializeDecoderFailWith(serializeFailureStringPoolFull, slot)
			return
		}
	}
	frozen := decoder.serializeDecoderBool()
	names := []*stringpool.StringGid{&state.CxIrStateNameMain, &state.CxIrStateNameSysInit, &state.CxIrStateNameOsArgs, &state.CxIrStateNameOs}
	for _, stateNameGid := range names {
		*stateNameGid = deserializeStringGid(decoder, &state.StringPool)
	}
	paths := decoder.serializeDecoderUint()
	if decoder.serializeDecoderError != nil {
		return
	}
	if paths > uint64(decoder.serializeDecoderRemaining()) {
		decoder.serializeDecoderFail(errSerializeTruncated)
		return
	}
	state.SourceFileMng.SourceFileMngPaths = make([]stringpool.StringGid, paths)
	for i := range state.SourceFileMng.SourceFileMngPaths {
		state.SourceFileMng.SourceFileMngPaths[i] = deserializeStringGid(decoder, &state.StringPool)
	}
	if frozen {
		state.StringPool.StringPoolFreeze()
	}
}

// deserializeStringGid reads a string Gid and checks that it names a slot.
func deserializeStringGid(decoder *serializeDecoder, pool *stringpool.StringPool) stringpool.StringGid {
	gid := decoder.serializeDecoderInt()
	if gid == int64(stringpool.StringGidNil) {
		return stringpool.StringGidNil
	}
	if !serializeStringGidValid(pool, gid) {
		decoder.serializeDecoderFailWith(serializeFailureStringGid, gid)
		return stringpool.StringGidNil
	}
	return stringpool.StringGid(gid)
}

// serializeStringGidValid is true when gid names a string of pool.
func serializeStringGidValid(pool *stringpool.StringPool, gid int64) bool {
	index := stringpool.StringGidReadIndex(stringpool.StringGid(gid))
	return stringpool.StringGid(gid) == stringpool.StringGidMake(stringpool.StringGidGenerationFirst, index) && uint64(index) < uint64(pool.StringPoolLen())
}

// ----------------------------------------------------------------
//                     Packages section

func serializePackages(prgrm *CXProgram, encoder *serializeEncoder) error {
	encoder.serializeEncoderLength(len(prgrm.CXPackages), prgrm.CXPackages == nil)
	for i := range prgrm.CXPackages {
		serializePackage(encoder, &prgrm.CXPackages[i])
	}
	return nil
}

func serializePackage(encoder *serializeEncoder, pkg *CXPackage) {
	encoder.serializeEncoderInt(int64(pkg.NameGid))
	encoder.serializeEncoderInt(int64(pkg.Index))
	serializeNameMap(encoder, pkg.Imports)
	serializeNameMap(encoder, pkg.Functions)
	serializeNameMap(encoder, pkg.Structs)
	keys := make([]CXPackageMethodKey, 0, len(pkg.Methods))
	for key := range pkg.Methods {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].CXPackageMethodKeyStruct != keys[j].CXPackageMethodKeyStruct {
			return keys[i].CXPackageMethodKeyStruct < keys[j].CXPackageMethodKeyStruct
		}
		return keys[i].CXPackageMethodKeyMethod < keys[j].CXPackageMethodKeyMethod
	})
	encoder.serializeEncoderLength(len(keys), pkg.Methods == nil)
	for _, key := range keys {
		encoder.serializeEncoderInt(int64(key.CXPackageMethodKeyStruct))
		encoder.serializeEncoderInt(int64(key.CXPackageMethodKeyMethod))
		encoder.serializeEncoderInt(int64(pkg.Methods[key]))
	}
	serializeOwnedStruct(encoder, pkg.Globals)
	encoder.serializeEncoderInt(int64(pkg.CurrentFunction))
}

func deserializePackages(prgrm *CXProgram, decoder *serializeDecoder) {
	packageCount := decoder.serializeDecoderLength(8)
	if packageCount < 0 {
		return
	}
	// OBJMODEL: state.CXPackageMng (manager storage) or []CXPackageGid, phase 4 #361.
	// Now a slice of objects, the arena of a compiled program.
	prgrm.CXPackages = make([]CXPackage, packageCount)
	for i := range prgrm.CXPackages {
		pkg := &prgrm.CXPackages[i]
		pkg.NameGid = stringpool.StringGid(decoder.serializeDecoderInt())
		pkg.Index = decoder.serializeDecoderIntValue()
		pkg.Imports = deserializeNameMap(decoder, func() CXPackageIndex { return CXPackageIndex(decoder.serializeDecoderIntValue()) })
		pkg.Functions = deserializeNameMap(decoder, func() CXFunctionGid { return CXFunctionGid(decoder.serializeDecoderInt()) })
		pkg.Structs = deserializeNameMap(decoder, func() CXStructIndex { return CXStructIndex(decoder.serializeDecoderIntValue()) })
		if count := decoder.serializeDecoderLength(3); count >= 0 {
			pkg.Methods = make(map[CXPackageMethodKey]CXFunctionGid, count)
			for j := 0; j < count; j++ {
				var key CXPackageMethodKey
				key.CXPackageMethodKeyStruct = stringpool.StringGid(decoder.serializeDecoderInt())
				key.CXPackageMethodKeyMethod = stringpool.StringGid(decoder.serializeDecoderInt())
				pkg.Methods[key] = CXFunctionGid(decoder.serializeDecoderInt())
			}
		}
		pkg.Globals = deserializeOwnedStruct(decoder)
		pkg.CurrentFunction = CXFunctionGid(decoder.serializeDecoderInt())
	}
}

// serializeNameMap writes a map from names to indexes in name Gid order.
func serializeNameMap[Index ~int | ~int64](encoder *serializeEncoder, names map[stringpool.StringGid]Index) {
	keys := make([]stringpool.StringGid, 0, len(names))
	for key := range names {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	encoder.serializeEncoderLength(len(keys), names == nil)
	for _, key := range keys {
		encoder.serializeEncoderInt(int64(key))
		encoder.serializeEncoderInt(int64(names[key]))
	}
}

func deserializeNameMap[Index ~int | ~int64](decoder *serializeDecoder, valueDecode func() Index) map[stringpool.StringGid]Index {
	entryCount := decoder.serializeDecoderLength(2)
	if entryCount < 0 {
		return nil
	}
	names := make(map[stringpool.StringGid]Index, entryCount)
	for i := 0; i < entryCount; i++ {
		key := stringpool.StringGid(decoder.serializeDecoderInt())
		names[key] = valueDecode()
	}
	return names
}

// ----------------------------------------------------------------
//                     Structs section

func serializeStructs(prgrm *CXProgram, encoder *serializeEncoder) {
	encoder.serializeEncoderLength(len(prgrm.CXStructs), prgrm.CXStructs == nil)
	for i := range prgrm.CXStructs {
		serializeStruct(encoder, &prgrm.CXStructs[i])
	}
}

func deserializeStructs(prgrm *CXProgram, decoder *serializeDecoder) {
	structCount := decoder.serializeDecoderLength(4)
	if structCount < 0 {
		return
	}
	// OBJMODEL: state.CXStructMng (manager storage) or []CXStructGid, phase 4 #336.
	// Now a slice of objects, the arena of a compiled program.
	prgrm.CXStructs = make([]CXStruct, structCount)
	for i := range prgrm.CXStructs {
		deserializeStruct(decoder, &prgrm.CXStructs[i])
	}
}

// ----------------------------------------------------------------
//                     Functions section

func serializeFunctions(prgrm *CXProgram, encoder *serializeEncoder) error {
	functionMng := &prgrm.CxIrState.CXFunctionMng
	return serializeMng(encoder, functionMng.CXFunctionMngObjects, functionMng.CXFunctionMngGids, functionMng.CXFunctionMngFreeIndexes, func(fn *CXFunction) error {
		return serializeFunction(prgrm, encoder, fn)
	})
}

// GCREACH: writes the GC root tables ListOfPointers and ListOfSlots,
// see docs/GarbageCollector.md.
func serializeFunction(prgrm *CXProgram, encoder *serializeEncoder, fn *CXFunction) error {
	encoder.serializeEncoderInt(int64(fn.Index))
	encoder.serializeEncoderInt(int64(fn.NameGid))
	encoder.serializeEncoderInt(int64(fn.Package))
	encoder.serializeEncoderInt(int64(fn.Opcode))
	encoder.serializeEncoderInt(int64(fn.LibraryCode))
	encoder.serializeEncoderInt(int64(fn.LibraryFunctionCode))
	serializeOwnedStruct(encoder, fn.Inputs)
	serializeOwnedStruct(encoder, fn.Outputs)
	encoder.serializeEncoderLength(len(fn.Expressions), fn.Expressions == nil)
	for i := range fn.Expressions {
		serializeExpression(encoder, &fn.Expressions[i])
	}
	encoder.serializeEncoderLength(len(fn.LocalVariables), fn.LocalVariables == nil)
	for _, localName := range fn.LocalVariables {
		encoder.serializeEncoderInt(int64(localName))
	}
	encoder.serializeEncoderInt(int64(fn.ExpressionCount))
	encoder.serializeEncoderPointer(fn.FrameSizeBytes)
	encoder.serializeEncoderInt(int64(fn.FileName))
	encoder.serializeEncoderInt(int64(fn.FileLine))
	encoder.serializeEncoderInt(int64(fn.FileColumn))
	encoder.serializeEncoderLength(len(fn.ListOfPointers), fn.ListOfPointers == nil)
	for _, arg := range fn.ListOfPointers {
		encoder.serializeEncoderBool(arg != nil)
		if arg != nil {
			if err := serializeArgument(prgrm, encoder, arg); err != nil {
				return err
			}
		}
	}
	encoder.serializeEncoderLength(len(fn.EscapeInputs), fn.EscapeInputs == nil)
	for _, escape := range fn.EscapeInputs {
		encoder.serializeEncoderUint(uint64(escape))
	}
	encoder.serializeEncoderLength(len(fn.ListOfSlots), fn.ListOfSlots == nil)
	for i := range fn.ListOfSlots {
		slot := &fn.ListOfSlots[i]
		encoder.serializeEncoderPointer(slot.CXFunctionSlotOffset)
		encoder.serializeEncoderPointers(slot.CXFunctionSlotLengths)
		encoder.serializeEncoderInt(int64(slot.CXFunctionSlotType))
		encoder.serializeEncoderInts(slot.CXFunctionSlotSpecifiers)
		strct, err := serializeStructReference(prgrm, slot.CXFunctionSlotStruct)
		if err != nil {
			return err
		}
		encoder.serializeEncoderInt(strct)
	}
	return nil
}

func deserializeFunctions(prgrm *CXProgram, decoder *serializeDecoder) {
	objects, gids, freeIndexes := deserializeMng(decoder, serializeNameCXFunctionMng, CXFunctionGidMake, func(fn *CXFunction) {
		deserializeFunction(prgrm, decoder, fn)
	})
	if decoder.serializeDecoderError != nil {
		return
	}
	prgrm.CxIrState.CXFunctionMng = CXFunctionMng{objects, gids, freeIndexes}
}

// GCREACH: reads the GC root tables ListOfPointers and ListOfSlots,
// see docs/GarbageCollector.md.
func deserializeFunction(prgrm *CXProgram, decoder *serializeDecoder, fn *CXFunction) {
	fn.Index = decoder.serializeDecoderIntValue()
	fn.NameGid = stringpool.StringGid(decoder.serializeDecoderInt())
	fn.Package = CXPackageIndex(decoder.serializeDecoderIntValue())
	fn.Opcode = decoder.serializeDecoderIntValue()
	fn.LibraryCode = decoder.serializeDecoderIntValue()
	fn.LibraryFunctionCode = decoder.serializeDecoderIntValue()
	if fn.Opcode == opcodetable.OpLibraryCall && (fn.LibraryCode <= 0 || fn.LibraryCode >= opcodetable.LibraryCount || fn.LibraryFunctionCode <= 0) {
		decoder.serializeDecoderFailWith(serializeFailureLibraryFunction, fn.Index, fn.LibraryCode, fn.LibraryFunctionCode)
	}
	fn.Inputs = deserializeOwnedStruct(decoder)
	fn.Outputs = deserializeOwnedStruct(decoder)
	if elementCount := decoder.serializeDecoderLength(5); elementCount >= 0 {
		fn.Expressions = make([]CXExpression, elementCount)
		for i := range fn.Expressions {
			deserializeExpression(decoder, &fn.Expressions[i])
		}
	}
	if elementCount := decoder.serializeDecoderLength(1); elementCount >= 0 {
		fn.LocalVariables = make([]stringpool.StringGid, elementCount)
		for i := range fn.LocalVariables {
			fn.LocalVariables[i] = stringpool.StringGid(decoder.serializeDecoderInt())
		}
	}
	fn.ExpressionCount = decoder.serializeDecoderIntValue()
	fn.FrameSizeBytes = decoder.serializeDecoderPointer()
	fn.FileName = SourceFileGid(decoder.serializeDecoderInt())
	fn.FileLine = decoder.serializeDecoderIntValue()
	fn.FileColumn = decoder.serializeDecoderIntValue()
	if elementCount := decoder.serializeDecoderLength(1); elementCount >= 0 {
		// OBJMODEL: state.CXArgumentMng (manager storage) or []CXArgumentGid, phase 4 #326.
		// Now a slice of pointers, as compiled programs hold the GC roots.
		fn.ListOfPointers = make([]*CXArgument, elementCount)
		for i := range fn.ListOfPointers {
			if decoder.serializeDecoderBool() {
				// OBJMODEL: state.CXArgumentMng.CXArgumentCreate(), phase 4 #326.
				// Now a heap literal, as compiled programs hold the GC roots.
				fn.ListOfPointers[i] = &CXArgument{}
				deserializeArgument(prgrm, decoder, fn.ListOfPointers[i])
			}
		}
	}
	if elementCount := decoder.serializeDecoderLength(1); elementCount >= 0 {
		fn.EscapeInputs = make([]CXFunctionEscape, elementCount)
		for i := range fn.EscapeInputs {
			escape := decoder.serializeDecoderUint()
			if escape > uint64(CXFunctionEscapeHeap) {
				decoder.serializeDecoderFailWith(serializeFailureEscape, escape)
				return
			}
			fn.EscapeInputs[i] = CXFunctionEscape(escape)
		}
	}
	if elementCount := decoder.serializeDecoderLength(5); elementCount >= 0 {
		fn.ListOfSlots = make([]CXFunctionSlot, elementCount)
		for i := range fn.ListOfSlots {
			slot := &fn.ListOfSlots[i]
			slot.CXFunctionSlotOffset = decoder.serializeDecoderPointer()
			slot.CXFunctionSlotLengths = decoder.serializeDecoderPointers()
			slot.CXFunctionSlotType = valuetypes.CxTypeCode(decoder.serializeDecoderIntValue())
			slot.CXFunctionSlotSpecifiers = decoder.serializeDecoderInts()
			slot.CXFunctionSlotStruct = deserializeStructReference(prgrm, decoder)
		}
	}
}

// ----------------------------------------------------------------
//                     Expressions section

func serializeExpression(encoder *serializeEncoder, expr *CXExpression) {
	encoder.serializeEncoderInt(int64(expr.ExpressionType))
	encoder.serializeEncoderUint(uint64(expr.ExpressionScopeOpenCount))
	encoder.serializeEncoderUint(uint64(expr.ExpressionScopeCloseCount))
	encoder.serializeEncoderInt(int64(expr.Index))
	encoder.serializeEncoderInt(int64(expr.Type))
}

func deserializeExpression(decoder *serializeDecoder, expr *CXExpression) {
	expr.ExpressionType = CXExpressionType(decoder.serializeDecoderIntValue())
	expr.ExpressionScopeOpenCount = deserializeUint8(decoder)
	expr.ExpressionScopeCloseCount = deserializeUint8(decoder)
	expr.Index = decoder.serializeDecoderIntValue()
	expr.Type = CXOperationType(decoder.serializeDecoderIntValue())
}

func serializeExpressions(prgrm *CXProgram, encoder *serializeEncoder) error {
	encoder.serializeEncoderLength(len(prgrm.CXAtomicOps), prgrm.CXAtomicOps == nil)
	for i := range prgrm.CXAtomicOps {
		op := &prgrm.CXAtomicOps[i]
		serializeOwnedStruct(encoder, op.Inputs)
		serializeOwnedStruct(encoder, op.Outputs)
		encoder.serializeEncoderInt(int64(op.Callee))
		encoder.serializeEncoderInt(int64(op.EnclosingFunction))
		encoder.serializeEncoderInt(int64(op.Package))
		encoder.serializeEncoderInt(int64(op.Label))
		encoder.serializeEncoderInt(int64(op.ThenDelta))
		encoder.serializeEncoderInt(int64(op.ElseDelta))
	}
	lineMng := &prgrm.CxIrState.CXLineMng
	return serializeMng(encoder, lineMng.CXLineMngObjects, lineMng.CXLineMngGids, lineMng.CXLineMngFreeIndexes, func(line *CXLine) error {
		encoder.serializeEncoderInt(int64(line.FileName))
		encoder.serializeEncoderInt(int64(line.LineSourceIndex))
		encoder.serializeEncoderInt(int64(line.LineColumn))
		encoder.serializeEncoderInt(int64(line.LineSourceTextGid))
		return nil
	})
}

func deserializeExpressions(prgrm *CXProgram, decoder *serializeDecoder) {
	if elementCount := decoder.serializeDecoderLength(8); elementCount >= 0 {
		// OBJMODEL: state.CXAtomicOperatorMng (manager storage) or []CXAtomicOperatorGid, phase 4 #341.
		// Now a slice of objects, the arena of a compiled program.
		prgrm.CXAtomicOps = make([]CXAtomicOperator, elementCount)
		for i := range prgrm.CXAtomicOps {
			op := &prgrm.CXAtomicOps[i]
			op.Inputs = deserializeOwnedStruct(decoder)
			op.Outputs = deserializeOwnedStruct(decoder)
			op.Callee = CXFunctionGid(decoder.serializeDecoderInt())
			op.EnclosingFunction = CXFunctionGid(decoder.serializeDecoderInt())
			if !serializeFunctionGidValid(prgrm, op.Callee) || !serializeFunctionGidValid(prgrm, op.EnclosingFunction) {
				decoder.serializeDecoderFailWith(serializeFailureExpressionFunction, i, int64(op.Callee), int64(op.EnclosingFunction))
				return
			}
			op.Package = CXPackageIndex(decoder.serializeDecoderIntValue())
			op.Label = stringpool.StringGid(decoder.serializeDecoderInt())
			op.ThenDelta = decoder.serializeDecoderIntValue()
			op.ElseDelta = decoder.serializeDecoderIntValue()
		}
	}
	objects, gids, freeIndexes := deserializeMng(decoder, serializeNameCXLineMng, CXLineGidMake, func(line *CXLine) {
		line.FileName = SourceFileGid(decoder.serializeDecoderInt())
		line.LineSourceIndex = decoder.serializeDecoderIntValue()
		line.LineColumn = decoder.serializeDecoderIntValue()
		line.LineSourceTextGid = stringpool.StringGid(decoder.serializeDecoderInt())
	})
	if decoder.serializeDecoderError != nil {
		return
	}
	prgrm.CxIrState.CXLineMng = CXLineMng{objects, gids, freeIndexes}
}

// ----------------------------------------------------------------
//                     Arguments section

func serializeArgument(prgrm *CXProgram, encoder *serializeEncoder, arg *CXArgument) error {
	encoder.serializeEncoderInt(int64(arg.NameGid))
	encoder.serializeEncoderInt(int64(arg.Index))
	encoder.serializeEncoderInt(int64(arg.Package))
	encoder.serializeEncoderPointers(arg.Lengths)
	encoder.serializeEncoderInts(arg.DereferenceOperations)
	encoder.serializeEncoderInts(arg.DeclarationSpecifiers)
	encoder.serializeEncoderLength(len(arg.Indexes), arg.Indexes == nil)
	for _, index := range arg.Indexes {
		encoder.serializeEncoderInt(int64(index))
	}
	for _, list := range [][]CXArgumentIndex{arg.Fields, arg.Inputs, arg.Outputs} {
		encoder.serializeEncoderLength(len(list), list == nil)
		for _, index := range list {
			encoder.serializeEncoderInt(int64(index))
		}
	}
	encoder.serializeEncoderInt(int64(arg.Type))
	encoder.serializeEncoderInt(int64(arg.PointerTargetType))
	encoder.serializeEncoderPointer(arg.SizeBytes)
	encoder.serializeEncoderPointer(arg.Offset)
	encoder.serializeEncoderInt(int64(arg.PassBy))
	encoder.serializeEncoderInt(int64(arg.ArgDetails))
	strct, err := serializeStructReference(prgrm, arg.StructType)
	if err != nil {
		return err
	}
	encoder.serializeEncoderInt(strct)
	encoder.serializeEncoderBool(arg.PreviouslyDeclared)
	return nil
}

func deserializeArgument(prgrm *CXProgram, decoder *serializeDecoder, arg *CXArgument) {
	arg.NameGid = stringpool.StringGid(decoder.serializeDecoderInt())
	arg.Index = decoder.serializeDecoderIntValue()
	arg.Package = CXPackageIndex(decoder.serializeDecoderIntValue())
	arg.Lengths = decoder.serializeDecoderPointers()
	arg.DereferenceOperations = decoder.serializeDecoderInts()
	arg.DeclarationSpecifiers = decoder.serializeDecoderInts()
	if elementCount := decoder.serializeDecoderLength(1); elementCount >= 0 {
		arg.Indexes = make([]CXTypeSignatureIndex, elementCount)
		for i := range arg.Indexes {
			arg.Indexes[i] = CXTypeSignatureIndex(decoder.serializeDecoderIntValue())
		}
	}
	for _, list := range []*[]CXArgumentIndex{&arg.Fields, &arg.Inputs, &arg.Outputs} {
		if elementCount := decoder.serializeDecoderLength(1); elementCount >= 0 {
			*list = make([]CXArgumentIndex, elementCount)
			for i := range *list {
				(*list)[i] = CXArgumentIndex(decoder.serializeDecoderIntValue())
			}
		}
	}
	arg.Type = valuetypes.CxTypeCode(decoder.serializeDecoderIntValue())
	arg.PointerTargetType = valuetypes.CxTypeCode(decoder.serializeDecoderIntValue())
	arg.SizeBytes = decoder.serializeDecoderPointer()
	arg.Offset = decoder.serializeDecoderPointer()
	arg.PassBy = decoder.serializeDecoderIntValue()
	arg.ArgDetails = CXArgumentDebugGid(decoder.serializeDecoderInt())
	arg.StructType = deserializeStructReference(prgrm, decoder)
	arg.PreviouslyDeclared = decoder.serializeDecoderBool()
}

func serializeArguments(prgrm *CXProgram, encoder *serializeEncoder) error {
	arguments := &prgrm.CxIrState.CXArgumentMng
	err := serializeMng(encoder, arguments.CXArgumentMngObjects, arguments.CXArgumentMngGids, arguments.CXArgumentMngFreeIndexes, func(arg *CXArgument) error { return serializeArgument(prgrm, encoder, arg) })
	if err != nil {
		return err
	}
	debug := &prgrm.CxIrState.CXArgumentDebugMng
	return serializeMng(encoder, debug.CXArgumentDebugMngObjects, debug.CXArgumentDebugMngGids, debug.CXArgumentDebugMngFreeIndexes, func(details *CXArgumentDebug) error {
		encoder.serializeEncoderInt(int64(details.FileName))
		encoder.serializeEncoderInt(int64(details.FileLine))
		encoder.serializeEncoderInt(int64(details.FileColumn))
		return nil
	})
}

func deserializeArguments(prgrm *CXProgram, decoder *serializeDecoder) {
	argumentObjects, argumentGids, argumentFreeIndexes := deserializeMng(decoder, serializeNameCXArgumentMng, CXArgumentGidMake, func(arg *CXArgument) { deserializeArgument(prgrm, decoder, arg) })
	if decoder.serializeDecoderError != nil {
		return
	}
	prgrm.CxIrState.CXArgumentMng = CXArgumentMng{argumentObjects, argumentGids, argumentFreeIndexes}
	argumentDebugObjects, argumentDebugGids, argumentDebugFreeIndexes := deserializeMng(decoder, serializeNameCXArgumentDebugMng, CXArgumentDebugGidMake, func(details *CXArgumentDebug) {
		details.FileName = SourceFileGid(decoder.serializeDecoderInt())
		details.FileLine = decoder.serializeDecoderIntValue()
		details.FileColumn = decoder.serializeDecoderIntValue()
	})
	if decoder.serializeDecoderError != nil {
		return
	}
	prgrm.CxIrState.CXArgumentDebugMng = CXArgumentDebugMng{argumentDebugObjects, argumentDebugGids, argumentDebugFreeIndexes}
}

// ----------------------------------------------------------------
//                     Type signatures section

func serializeTypeSignatures(prgrm *CXProgram, encoder *serializeEncoder) error {
	state := prgrm.CxIrState
	signatures := &state.CXTypeSignatureMng
	err := serializeMng(encoder, signatures.CXTypeSignatureMngObjects, signatures.CXTypeSignatureMngGids, signatures.CXTypeSignatureMngFreeIndexes, func(signature *CXTypeSignature) error {
		encoder.serializeEncoderInt(int64(signature.Index))
		encoder.serializeEncoderInt(int64(signature.NameGid))
		encoder.serializeEncoderPointer(signature.Offset)
		encoder.serializeEncoderInt(int64(signature.Type))
		encoder.serializeEncoderInt(int64(signature.Package))
		encoder.serializeEncoderInt(int64(signature.PassBy))
		encoder.serializeEncoderBool(signature.Deref)
		encoder.serializeEncoderInt(int64(signature.Meta))
		encoder.serializeEncoderInt(int64(signature.ArgDetails))
		return nil
	})
	if err != nil {
		return err
	}
	arrays := &state.CXTypeSignatureArrayMng
	err = serializeMng(encoder, arrays.CXTypeSignatureArrayMngObjects, arrays.CXTypeSignatureArrayMngGids, arrays.CXTypeSignatureArrayMngFreeIndexes, func(array *CXTypeSignatureArray) error {
		encoder.serializeEncoderInt(int64(array.Meta))
		encoder.serializeEncoderPointers(array.Lengths)
		encoder.serializeEncoderLength(len(array.Indexes), array.Indexes == nil)
		for _, index := range array.Indexes {
			encoder.serializeEncoderInt(int64(index))
		}
		return nil
	})
	if err != nil {
		return err
	}
	structs := &state.CXTypeSignatureStructMng
	return serializeMng(encoder, structs.CXTypeSignatureStructMngObjects, structs.CXTypeSignatureStructMngGids, structs.CXTypeSignatureStructMngFreeIndexes, func(signature *CXTypeSignatureStruct) error {
		encoder.serializeEncoderLength(len(signature.Fields), signature.Fields == nil)
		for _, field := range signature.Fields {
			encoder.serializeEncoderInt(int64(field))
		}
		strct, err := serializeStructReference(prgrm, signature.StructType)
		encoder.serializeEncoderInt(strct)
		return err
	})
}

func deserializeTypeSignatures(prgrm *CXProgram, decoder *serializeDecoder) {
	state := prgrm.CxIrState
	typeSignatureObjects, typeSignatureGids, typeSignatureFreeIndexes := deserializeMng(decoder, serializeNameCXTypeSignatureMng, CXTypeSignatureGidMake, func(signature *CXTypeSignature) {
		signature.Index = CXTypeSignatureIndex(decoder.serializeDecoderIntValue())
		signature.NameGid = stringpool.StringGid(decoder.serializeDecoderInt())
		signature.Offset = decoder.serializeDecoderPointer()
		signature.Type = CXTypeSignatureType(decoder.serializeDecoderIntValue())
		signature.Package = CXPackageIndex(decoder.serializeDecoderIntValue())
		signature.PassBy = decoder.serializeDecoderIntValue()
		signature.Deref = decoder.serializeDecoderBool()
		signature.Meta = decoder.serializeDecoderIntValue()
		signature.ArgDetails = CXArgumentDebugGid(decoder.serializeDecoderInt())
	})
	if decoder.serializeDecoderError != nil {
		return
	}
	state.CXTypeSignatureMng = CXTypeSignatureMng{typeSignatureObjects, typeSignatureGids, typeSignatureFreeIndexes}
	typeSignatureArrayObjects, typeSignatureArrayGids, typeSignatureArrayFreeIndexes := deserializeMng(decoder, serializeNameCXTypeSignatureArrayMng, CXTypeSignatureArrayGidMake, func(array *CXTypeSignatureArray) {
		array.Meta = decoder.serializeDecoderIntValue()
		array.Lengths = decoder.serializeDecoderPointers()
		if elementCount := decoder.serializeDecoderLength(1); elementCount >= 0 {
			array.Indexes = make([]CXTypeSignatureIndex, elementCount)
			for i := range array.Indexes {
				array.Indexes[i] = CXTypeSignatureIndex(decoder.serializeDecoderIntValue())
			}
		}
	})
	if decoder.serializeDecoderError != nil {
		return
	}
	state.CXTypeSignatureArrayMng = CXTypeSignatureArrayMng{typeSignatureArrayObjects, typeSignatureArrayGids, typeSignatureArrayFreeIndexes}
	typeSignatureStructObjects, typeSignatureStructGids, typeSignatureStructFreeIndexes := deserializeMng(decoder, serializeNameCXTypeSignatureStructMng, CXTypeSignatureStructGidMake, func(signature *CXTypeSignatureStruct) {
		if elementCount := decoder.serializeDecoderLength(1); elementCount >= 0 {
			signature.Fields = make([]CXArgumentIndex, elementCount)
			for i := range signature.Fields {
				signature.Fields[i] = CXArgumentIndex(decoder.serializeDecoderIntValue())
			}
		}
		signature.StructType = deserializeStructReference(prgrm, decoder)
	})
	if decoder.serializeDecoderError != nil {
		return
	}
	state.CXTypeSignatureStructMng = CXTypeSignatureStructMng{typeSignatureStructObjects, typeSignatureStructGids, typeSignatureStructFreeIndexes}
}

// ----------------------------------------------------------------
//                     Memory section

// serializeMemory writes the size of the memory and, when includeMemory is
// set, the bytes from its first to its last nonzero byte.
func serializeMemory(prgrm *CXProgram, encoder *serializeEncoder, includeMemory bool) {
	memorySizeBytes, start, memory := uint64(len(prgrm.Memory)), 0, prgrm.Memory
	if memory == nil {
		initial := &prgrm.ProgramMemoryInitial
		memorySizeBytes, start, memory = uint64(initial.ProgramMemoryInitialSizeBytes), int(initial.ProgramMemoryInitialStart), initial.ProgramMemoryInitialBytes
	}
	encoder.serializeEncoderUint(memorySizeBytes)
	encoder.serializeEncoderBool(includeMemory)
	if !includeMemory {
		return
	}
	first, last := 0, len(memory)
	for first < last && memory[first] == 0 {
		first++
	}
	for last > first && memory[last-1] == 0 {
		last--
	}
	address := uint64(start + first)
	if first == last {
		// The bytes of an empty memory are a slice of length 0, not nil.
		address, memory = memorySizeBytes, []byte{}
		first, last = 0, 0
	}
	encoder.serializeEncoderUint(address)
	encoder.serializeEncoderByteSlice(memory[first:last])
}

func deserializeMemory(prgrm *CXProgram, decoder *serializeDecoder) {
	memorySizeBytes := decoder.serializeDecoderUint()
	included := decoder.serializeDecoderBool()
	if decoder.serializeDecoderError != nil {
		return
	}
	limit := uint64(prgrm.Heap.StartsAt) + uint64(prgrm.Heap.SizeBytes)
	if memorySizeBytes > uint64(valuetypes.InvalidPointer) || memorySizeBytes > limit+uint64(prgrm.Stack.SizeBytes)+uint64(prgrm.Data.SizeBytes) {
		decoder.serializeDecoderFailWith(serializeFailureMemorySize, memorySizeBytes, prgrm.Stack.SizeBytes, prgrm.Data.SizeBytes, prgrm.Heap.SizeBytes)
		return
	}
	initial := &prgrm.ProgramMemoryInitial
	initial.ProgramMemoryInitialSizeBytes = valuetypes.CxMemoryAddress(memorySizeBytes)
	if !included {
		return
	}
	first := decoder.serializeDecoderUint()
	stored := decoder.serializeDecoderByteSlice()
	if decoder.serializeDecoderError != nil {
		return
	}
	if first > memorySizeBytes || uint64(len(stored)) > memorySizeBytes-first {
		decoder.serializeDecoderFailWith(serializeFailureMemoryFit, len(stored), first, memorySizeBytes)
		return
	}
	initial.ProgramMemoryInitialStart = valuetypes.CxMemoryAddress(first)
	initial.ProgramMemoryInitialBytes = stored
}

// serializeLibraries writes a set of system libraries as its length and one
// bool per library number. The libraries from clock on are written only up
// to the last one marked, so a program that uses none keeps its bytes (#822).
func serializeLibraries(encoder *serializeEncoder, libraries *[opcodetable.LibraryCount]bool) {
	count := opcodetable.LibraryCodeClock
	for library := opcodetable.LibraryCodeClock; library < len(libraries); library++ {
		if libraries[library] {
			count = library + 1
		}
	}
	encoder.serializeEncoderUint(uint64(count))
	for _, marked := range libraries[:count] {
		encoder.serializeEncoderBool(marked)
	}
}

// deserializeLibraries reads a set that serializeLibraries wrote. A program
// with fewer libraries than clock or more than this cx knows fails.
func deserializeLibraries(decoder *serializeDecoder, libraries *[opcodetable.LibraryCount]bool) {
	count := decoder.serializeDecoderUint()
	if decoder.serializeDecoderError == nil && (count < opcodetable.LibraryCodeClock || count > uint64(len(libraries))) {
		decoder.serializeDecoderFailWith(serializeFailureLibraries, count, len(libraries))
		return
	}
	*libraries = [opcodetable.LibraryCount]bool{}
	for library := range libraries[:min(count, uint64(len(libraries)))] {
		libraries[library] = decoder.serializeDecoderBool()
	}
}

// serializeOpcodeSet writes set as its number of words and the words.
func serializeOpcodeSet(encoder *serializeEncoder, set *opcodetable.OpcodeSet) {
	encoder.serializeEncoderUint(uint64(len(set)))
	for _, word := range set {
		encoder.serializeEncoderUint(word)
	}
}

// deserializeOpcodeSet reads a set that serializeOpcodeSet wrote. A program
// with another opcode table size fails.
func deserializeOpcodeSet(decoder *serializeDecoder, set *opcodetable.OpcodeSet) {
	if count := decoder.serializeDecoderUint(); decoder.serializeDecoderError == nil && count != uint64(len(set)) {
		decoder.serializeDecoderFailWith(serializeFailureOpcodeSet, count, len(set))
		return
	}
	for word := range set {
		set[word] = decoder.serializeDecoderUint()
	}
}

// serializeFunctionGidValid reports whether gid is CXFunctionGidNil or names
// a function of prgrm.
func serializeFunctionGidValid(prgrm *CXProgram, gid CXFunctionGid) bool {
	if gid == CXFunctionGidNil {
		return true
	}
	functionMng := &prgrm.CxIrState.CXFunctionMng
	return functionMng.CXFunctionFind(gid) != nil
}

// deserializeOutputMode reads the output mode of a program. A mode this cx
// does not have fails.
func deserializeOutputMode(decoder *serializeDecoder, mode *output.CxIrRunOutputMode) {
	if modeCode := decoder.serializeDecoderUint(); decoder.serializeDecoderError == nil {
		if modeCode >= uint64(output.CxIrRunOutputModeCount) {
			decoder.serializeDecoderFailWith(serializeFailureOutputMode, modeCode, output.CxIrRunOutputModeCount)
			return
		}
		*mode = output.CxIrRunOutputMode(modeCode)
	}
}
