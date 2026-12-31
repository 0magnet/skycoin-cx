package cxiropcodes

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// structField is one field of a struct sys/cxir declares.
type structField struct {
	structFieldName ast.CXNameText
	structFieldType valuetypes.CxTypeCode
}

// structDeclarations are the structs of sys/cxir, with the fields and
// sizes of ir.Instr, ir.Slot, ir.Local and ir.Line, packed as CX packs a
// struct, so a program fills them directly (decision D153).
var structDeclarations = [...]struct {
	structDeclarationName   ast.CXNameText
	structDeclarationFields []structField
}{
	{"CxInstruction", []structField{
		{"Opcode", valuetypes.CxTypeCodeUi16}, {"Mode", valuetypes.CxTypeCodeUi16}, {"A", valuetypes.CxTypeCodeUi32}, {"B", valuetypes.CxTypeCodeUi32}, {"C", valuetypes.CxTypeCodeUi32},
		{"D", valuetypes.CxTypeCodeUi32}, {"N", valuetypes.CxTypeCodeUi32}, {"M", valuetypes.CxTypeCodeUi32}, {"Aux", valuetypes.CxTypeCodeUi32},
	}},
	{"CxFrameSlot", []structField{{"Offset", valuetypes.CxTypeCodeUi32}, {"Size", valuetypes.CxTypeCodeUi32}}},
	{"CxFrameLocal", []structField{
		{"Offset", valuetypes.CxTypeCodeUi32}, {"Size", valuetypes.CxTypeCodeUi32}, {"Name", valuetypes.CxTypeCodeUi32}, {"TypeName", valuetypes.CxTypeCodeUi32}, {"Type", valuetypes.CxTypeCodeI32},
	}},
	{"CxSourceLine", []structField{{"ProgramCounter", valuetypes.CxTypeCodeUi32}, {"File", valuetypes.CxTypeCodeUi32}, {"Number", valuetypes.CxTypeCodeUi32}}},
}

// PackageRegister adds the cxir package and its structs to prgrm. The
// functions of sys/cxir are the opcodes of opcodetable.OpcodeGroupCxir,
// which CxirOpcodeDispatch runs on the old loop and the vm runs itself
// (decision D153).
func PackageRegister(prgrm *ast.CXProgram) {
	cxirPkg := ast.PackageMake(prgrm.CXProgramNameIntern("cxir"))
	pkgIdx := prgrm.PackageAdd(cxirPkg)
	// PackageAdd returns the index of the package in the arena.
	cxirPkg = &prgrm.CXPackages[pkgIdx]
	for _, declaration := range structDeclarations {
		strct := ast.StructMake(prgrm.CXProgramNameIntern(declaration.structDeclarationName))
		for _, field := range declaration.structDeclarationFields {
			_, arg := ast.ArgumentMake(prgrm, prgrm.CXProgramNameIntern(field.structFieldName), ast.SourceFileGidNil, 0)
			arg.TypeSet(field.structFieldType).PackageSet(cxirPkg)
			strct.FieldAdd(prgrm, arg)
		}
		cxirPkg.StructAdd(prgrm, strct)
	}
}
