// Package gidtag is the one table of the Gid type tags, see
// docs/GidVariants.md. A tag is fixed forever, like an opcode number, and a
// removed handle keeps its tag. It imports nothing, so ir can use it without
// fmt (docs/Microcontrollers.md).
package gidtag

//go:generate go run ../t1-cx-tools-gidtaggen -root ..

// The tag ranges of decision D154. Tag 0x00 is GidNil and 0x80 to 0xFF are
// never used, so every valid Gid is positive.
var (
	GidTagRangeCompiler      = GidTagRange{"compiler and IR objects, interned pools", 0x01, 0x1F}
	GidTagRangeSystemLibrary = GidTagRange{"system library resources", 0x20, 0x3F}
	GidTagRangeReflect       = GidTagRange{"sys/reflect, sys/meta, sys/cxir and sys/compiler handles", 0x40, 0x5F}
	GidTagRangeReserved      = GidTagRange{"reserved", 0x60, 0x7F}
)

// GidTagRangeTable lists the ranges in tag order.
var GidTagRangeTable = []GidTagRange{GidTagRangeCompiler, GidTagRangeSystemLibrary, GidTagRangeReflect, GidTagRangeReserved}

// GidTagTable is every tag in use. Run go generate in this directory, or make
// generate-gidtags, after changing it.
var GidTagTable = []GidTagDefinition{
	{"CXProgram", 0x01, GidVariantObject, GidTagRangeCompiler, "t3-cx-core-ast"},
	{"CXPackage", 0x02, GidVariantObject, GidTagRangeCompiler, "t3-cx-core-ast"},
	{"CXFunction", 0x03, GidVariantObject, GidTagRangeCompiler, "t3-cx-core-ast"},
	{"CXNativeFunction", 0x04, GidVariantObject, GidTagRangeCompiler, "t3-cx-core-ast"},
	{"CXStruct", 0x05, GidVariantObject, GidTagRangeCompiler, "t3-cx-core-ast"},
	{"CXExpression", 0x06, GidVariantObject, GidTagRangeCompiler, "t3-cx-core-ast"},
	{"CXAtomicOperator", 0x07, GidVariantObject, GidTagRangeCompiler, "t3-cx-core-ast"},
	{"CXLine", 0x08, GidVariantObject, GidTagRangeCompiler, "t3-cx-core-ast"},
	{"CXArgument", 0x09, GidVariantObject, GidTagRangeCompiler, "t3-cx-core-ast"},
	{"CXArgumentDebug", 0x0A, GidVariantObject, GidTagRangeCompiler, "t3-cx-core-ast"},
	{"CXTypeSignature", 0x0B, GidVariantObject, GidTagRangeCompiler, "t3-cx-core-ast"},
	{"CXTypeSignatureArray", 0x0C, GidVariantObject, GidTagRangeCompiler, "t3-cx-core-ast"},
	{"CXTypeSignatureStruct", 0x0D, GidVariantObject, GidTagRangeCompiler, "t3-cx-core-ast"},
	{"CXCall", 0x0E, GidVariantObject, GidTagRangeCompiler, "t3-cx-core-ast"},
	{"String", 0x0F, GidVariantInterned, GidTagRangeCompiler, "t2-cx-core-stringpool"},
	{"SourceFile", 0x10, GidVariantInterned, GidTagRangeCompiler, "t3-cx-core-ast"},
	{"ReflectTypeName", 0x11, GidVariantInterned, GidTagRangeCompiler, "t2-cx-core-reflecttable"},
	{"CxirName", 0x12, GidVariantInterned, GidTagRangeCompiler, "t2-cx-runtime-ir"},
	{"ReflectType", 0x40, GidVariantType, GidTagRangeReflect, "t2-cx-core-reflecttable"},
	{"ReflectFunction", 0x41, GidVariantInterned, GidTagRangeReflect, "t2-cx-core-reflecttable"},
	{"MetaPackage", 0x42, GidVariantInterned, GidTagRangeReflect, "t2-cx-core-reflecttable"},
	{"CxirImage", 0x43, GidVariantLibraryResource, GidTagRangeReflect, "t2-cx-runtime-ir"},
	{"CompilerAst", 0x44, GidVariantLibraryResource, GidTagRangeReflect, "t4-cx-library-compileropcodes"},
	{"CommandRun", 0x20, GidVariantLibraryResource, GidTagRangeSystemLibrary, "t1-cx-library-osprocstate"},
	{"HostAbiString", 0x21, GidVariantLibraryResource, GidTagRangeSystemLibrary, "t1-cx-core-cxabi"},
	{"HostAbiBuffer", 0x22, GidVariantLibraryResource, GidTagRangeSystemLibrary, "t1-cx-core-cxabi"},
	{"HostAbiOsFileDescriptor", 0x23, GidVariantLibraryResource, GidTagRangeSystemLibrary, "t1-cx-core-cxabi"},
	{"HashState", 0x24, GidVariantObject, GidTagRangeSystemLibrary, "t1-cx-core-cipherstate"},
	{"LlmContext", 0x25, GidVariantLibraryResource, GidTagRangeSystemLibrary, "t2-cx-host-cxabihostllmserver"},
	{"LlmDecode", 0x26, GidVariantLibraryResource, GidTagRangeSystemLibrary, "t2-cx-host-cxabihostllmserver"},
	{"CxAbiHostState", 0x27, GidVariantObject, GidTagRangeSystemLibrary, "t1-cx-core-cxabi"},
	{"CxAbiHostConnection", 0x28, GidVariantObject, GidTagRangeSystemLibrary, "t3-cx-host-cxabihostserver"},
}
