package astbuild

import (
	"bytes"
	"slices"

	syspackages "github.com/skycoin/skycoin-cx/t0-cx-compiler-built-in-package-names"
	stringpool "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-names-stored-once"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// importScopedDirectiveMaskingWarning is the text of the directive that makes
// masking in the function after it a warning, see #487 D14.
var importScopedDirectiveMaskingWarning = []byte("//cx:masking warning")

// ImportScopedDirectivesRead records the //cx:masking warning lines of the
// source of file, which the function on the next line takes.
func ImportScopedDirectivesRead(compileState *CxCompileState, file ast.SourceFileGid, source []byte) {
	if !bytes.Contains(source, importScopedDirectiveMaskingWarning) {
		return
	}
	for line, text := range bytes.Split(source, []byte("\n")) {
		if !bytes.Equal(bytes.TrimSpace(text), importScopedDirectiveMaskingWarning) {
			continue
		}
		if compileState.cxCompileStateImportScopedDirectives == nil {
			compileState.cxCompileStateImportScopedDirectives = make(map[importScopedDirectiveKey]bool)
		}
		compileState.cxCompileStateImportScopedDirectives[importScopedDirectiveKey{file, line + 1}] = true
	}
}

// importScopedDirectiveMasking reports whether the line before line of file
// holds //cx:masking warning.
func importScopedDirectiveMasking(compileState *CxCompileState, file ast.SourceFileGid, line int) bool {
	return compileState.cxCompileStateImportScopedDirectives[importScopedDirectiveKey{file, line - 1}]
}

// importScopedBegin forgets the locals and shorthands of the function before.
func importScopedBegin(compileState *CxCompileState) {
	compileState.cxCompileStateImportScoped = importScopedState{}
}

// ImportScopedDeclare declares import . "path" for names nil, and import
// (names) "path" otherwise, at line and column of currentFile. A scope of
// "file" brings the names into the file only, and "" into the package.
func ImportScopedDeclare(compileState *CxCompileState, path syspackages.PackageImportPathText, scope ImportScopeName, scopeLine int, scopeColumn int, names []ImportScopedName, currentFile ast.SourceFileGid, line int, column int) {
	prgrm := compileState.CxCompileStateAst
	if scope != ImportScopePackage && scope != ImportScopeFile {
		prgrm.CXProgramCompileErrorAddPosition(ast.CompileErrorCodeImportFormInvalid, currentFile, scopeLine, scopeColumn, ast.CompileErrorOperands{ast.CompileErrorOperandIntern(prgrm, "'"+ast.CompileErrorDescriptionText(scope)+"' cannot stand before an import, only file can")})
		return
	}
	ImportDeclareAt(compileState, path, currentFile, line, column)
	pkg, err := prgrm.CurrentPackageGet()
	if err != nil {
		CompileErrorStatementFailureAdd(compileState, err)
		return
	}
	source := prgrm.CXProgramNameIntern(importPathLastElement(path))
	if _, found := pkg.Imports[source]; !found {
		return
	}
	position := ast.CXProgramImportPosition{ImportFile: currentFile, ImportLine: line, ImportColumn: column}
	scoped := ast.CXProgramImportScoped{
		ImportScopedPackage:   pkg.NameGid,
		ImportScopedSource:    source,
		ImportScopedFile:      currentFile,
		ImportScopedFileScope: scope == ImportScopeFile,
		ImportScopedPosition:  position,
	}
	if names != nil {
		scoped.ImportScopedNames = []ast.CXProgramImportScopedName{}
	}
	for _, importedName := range names {
		nameGid := prgrm.CXProgramNameIntern(importedName.ImportScopedNameText)
		if importScopedListed(scoped.ImportScopedNames, nameGid) != nil {
			prgrm.CXProgramCompileErrorAddPosition(ast.CompileErrorCodeImportFormInvalid, currentFile, importedName.Line, importedName.Column, ast.CompileErrorOperands{ast.CompileErrorOperandIntern(prgrm, "'"+ast.CompileErrorDescriptionText(importedName.ImportScopedNameText)+"' is listed twice")})
			continue
		}
		scoped.ImportScopedNames = append(scoped.ImportScopedNames, ast.CXProgramImportScopedName{
			ImportScopedNameText:     nameGid,
			ImportScopedNamePosition: ast.CXProgramImportPosition{ImportFile: currentFile, ImportLine: importedName.Line, ImportColumn: importedName.Column},
		})
	}
	prgrm.ImportScoped = append(prgrm.ImportScoped, scoped)
}

// importScopedListed returns the entry of name in names, nil when it has none.
func importScopedListed(names []ast.CXProgramImportScopedName, importedName stringpool.StringGid) *ast.CXProgramImportScopedName {
	for index := range names {
		if names[index].ImportScopedNameText == importedName {
			return &names[index]
		}
	}
	return nil
}

// importScopedGlobal reports whether pkg has the global name.
func importScopedGlobal(prgrm *ast.CXProgram, pkg *ast.CXPackage, globalName stringpool.StringGid) bool {
	for _, fieldIdx := range pkg.Globals.Fields {
		if prgrm.CXTypeSignatureFromArrayGet(fieldIdx).NameGid == globalName {
			return true
		}
	}
	return false
}

// importScopedMember reports whether name is a global, function or type of
// source, or a function or constant of a built-in package.
func importScopedMember(compileState *CxCompileState, source *ast.CXPackage, memberName stringpool.StringGid) bool {
	prgrm := compileState.CxCompileStateAst
	if _, found := source.Functions[memberName]; found {
		return true
	}
	if _, found := source.Structs[memberName]; found {
		return true
	}
	if importScopedGlobal(prgrm, source, memberName) {
		return true
	}
	if !syspackages.PackageDefault(syspackages.PackageName(prgrm.CXProgramNameText(source.NameGid))) {
		return false
	}
	if _, found := prgrm.CXProgramNativeFind(&ast.NativeNames, source.NameGid, stringpool.StringGidNil, memberName); found {
		return true
	}
	_, found := prgrm.CXProgramNativeFind(&compileState.CxCompileStateConstants.CompilerConstantTableNames, source.NameGid, stringpool.StringGidNil, memberName)
	return found
}

// importScopedMembers lists the names of source an import of every name
// brings in, in name order.
func importScopedMembers(compileState *CxCompileState, source *ast.CXPackage) []stringpool.StringGid {
	prgrm := compileState.CxCompileStateAst
	var names []stringpool.StringGid
	for memberName := range source.Functions {
		names = append(names, memberName)
	}
	for memberName := range source.Structs {
		names = append(names, memberName)
	}
	for _, fieldIdx := range source.Globals.Fields {
		names = append(names, prgrm.CXTypeSignatureFromArrayGet(fieldIdx).NameGid)
	}
	sourceText := prgrm.CXProgramNameText(source.NameGid)
	if syspackages.PackageDefault(syspackages.PackageName(sourceText)) {
		for _, index := range []*ast.NativeNameIndex{&ast.NativeNames, &compileState.CxCompileStateConstants.CompilerConstantTableNames} {
			for _, entry := range index.NativeNameIndexPackage(syspackages.PackageName(sourceText)) {
				names = append(names, prgrm.CXProgramNameIntern(ast.CXNameText(entry.NativeNameEntryText[len(sourceText)+1:])))
			}
		}
	}
	// A name the compiler made, such as *init, is no member.
	names = slices.DeleteFunc(names, func(memberName stringpool.StringGid) bool {
		text := prgrm.CXProgramNameText(memberName)
		return text == "" || !(text[0] == '_' || text[0] >= 'a' && text[0] <= 'z' || text[0] >= 'A' && text[0] <= 'Z')
	})
	slices.SortFunc(names, func(left, right stringpool.StringGid) int {
		return bytes.Compare(prgrm.CXProgramNameBytes(left), prgrm.CXProgramNameBytes(right))
	})
	return slices.Compact(names)
}

// importScopedProvides returns the position at which scoped brings name
// into scope, and false when it does not.
func importScopedProvides(compileState *CxCompileState, scoped *ast.CXProgramImportScoped, importedName stringpool.StringGid) (ast.CXProgramImportPosition, bool) {
	prgrm := compileState.CxCompileStateAst
	position := scoped.ImportScopedPosition
	if scoped.ImportScopedNames != nil {
		listed := importScopedListed(scoped.ImportScopedNames, importedName)
		if listed == nil {
			return position, false
		}
		position = listed.ImportScopedNamePosition
	}
	source, err := prgrm.PackageGet(scoped.ImportScopedSource)
	if err != nil || !importScopedMember(compileState, source, importedName) {
		return position, false
	}
	return position, true
}

// importScopedFind returns the import into scope that brings name into file
// of pkg and its position, a file import before a package import, and nil
// when none does.
func importScopedFind(compileState *CxCompileState, pkg *ast.CXPackage, file ast.SourceFileGid, importedName stringpool.StringGid) (*ast.CXProgramImportScoped, ast.CXProgramImportPosition) {
	prgrm := compileState.CxCompileStateAst
	for _, fileScope := range [2]bool{true, false} {
		for index := range prgrm.ImportScoped {
			scoped := &prgrm.ImportScoped[index]
			if scoped.ImportScopedPackage != pkg.NameGid || scoped.ImportScopedFileScope != fileScope || fileScope && scoped.ImportScopedFile != file {
				continue
			}
			if position, found := importScopedProvides(compileState, scoped, importedName); found {
				return scoped, position
			}
		}
	}
	return nil, ast.CXProgramImportPosition{}
}

// importScopedDeclared reports whether name is a global, function, type or
// imported package of pkg, which an import into scope does not hide.
func importScopedDeclared(prgrm *ast.CXProgram, pkg *ast.CXPackage, importedName stringpool.StringGid) bool {
	if _, found := pkg.Functions[importedName]; found {
		return true
	}
	if _, found := pkg.Structs[importedName]; found {
		return true
	}
	if _, found := pkg.Imports[importedName]; found {
		return true
	}
	return importScopedGlobal(prgrm, pkg, importedName)
}

// ImportScopedSource returns the package an import into scope brings name of
// file of pkg from, nil when name is declared in pkg or no import brings it.
func ImportScopedSource(compileState *CxCompileState, pkg *ast.CXPackage, file ast.SourceFileGid, importedName stringpool.StringGid) *ast.CXPackage {
	prgrm := compileState.CxCompileStateAst
	if len(prgrm.ImportScoped) == 0 || importScopedDeclared(prgrm, pkg, importedName) {
		return nil
	}
	scoped, _ := importScopedFind(compileState, pkg, file, importedName)
	if scoped == nil {
		return nil
	}
	source, err := prgrm.PackageGet(scoped.ImportScopedSource)
	if err != nil {
		return nil
	}
	return source
}

// importScopedIdentifier returns the expressions of source.name for a name an
// import into scope brings in, as if the body had said source.name, and nil
// for any other name.
func importScopedIdentifier(compileState *CxCompileState, importedName stringpool.StringGid) []ast.CXExpression {
	prgrm := compileState.CxCompileStateAst
	if len(prgrm.ImportScoped) == 0 || compileState.cxCompileStateImportScoped.locals[importedName] {
		return nil
	}
	pkg, err := prgrm.CurrentPackageGet()
	if err != nil {
		CompileErrorStatementFailureAdd(compileState, err)
		return nil
	}
	source := ImportScopedSource(compileState, pkg, compileState.CxCompileStateFile, importedName)
	if source == nil {
		return nil
	}
	list := &prgrm.CxIrState.CompileErrorList
	line, column := list.CompileErrorListTokenLine, list.CompileErrorListTokenColumn
	exprs := PostfixExpressionField(compileState, primaryIdentifierExpressions(compileState, source.NameGid), prgrm.CXProgramNameText(importedName))
	if len(exprs) > 0 {
		if compileState.cxCompileStateImportScoped.shorthands == nil {
			compileState.cxCompileStateImportScoped.shorthands = make(map[importScopedShorthandKey]importScopedShorthand)
		}
		last := exprs[len(exprs)-1]
		compileState.cxCompileStateImportScoped.shorthands[importScopedShorthandKey{last.Index, last.Type}] = importScopedShorthand{shorthandName: importedName, line: line, column: column}
	}
	return exprs
}

// ImportScopedShortDeclaration returns the target of a := as the local it
// declares. A shorthand the parser read as pkg.name is the name again, which
// hides the import for the rest of the function.
func ImportScopedShortDeclaration(compileState *CxCompileState, target []ast.CXExpression) []ast.CXExpression {
	if len(target) == 0 || compileState.cxCompileStateImportScoped.shorthands == nil {
		return target
	}
	last := target[len(target)-1]
	shorthand, found := compileState.cxCompileStateImportScoped.shorthands[importScopedShorthandKey{last.Index, last.Type}]
	if !found {
		return target
	}
	if compileState.cxCompileStateImportScoped.locals == nil {
		compileState.cxCompileStateImportScoped.locals = make(map[stringpool.StringGid]bool)
	}
	compileState.cxCompileStateImportScoped.locals[shorthand.shorthandName] = true
	position := TokenPositionPush(compileState, shorthand.line, shorthand.column)
	defer TokenPositionPop(compileState, position)
	return primaryIdentifierExpressions(compileState, shorthand.shorthandName)
}

// ImportScopedLocalsDeclare records that the function being parsed declares
// the variables names, which hide the imports into scope from here on.
func ImportScopedLocalsDeclare(compileState *CxCompileState, names []*ast.CXArgument) {
	prgrm := compileState.CxCompileStateAst
	if len(prgrm.ImportScoped) == 0 {
		return
	}
	if compileState.cxCompileStateImportScoped.locals == nil {
		compileState.cxCompileStateImportScoped.locals = make(map[stringpool.StringGid]bool)
	}
	for _, localArgument := range names {
		if localArgument != nil {
			compileState.cxCompileStateImportScoped.locals[localArgument.NameGid] = true
		}
	}
}

// importScopedStruct returns the struct name an import into scope brings into
// file of pkg, nil when none does.
func importScopedStruct(compileState *CxCompileState, pkg *ast.CXPackage, file ast.SourceFileGid, structName stringpool.StringGid) *ast.CXStruct {
	prgrm := compileState.CxCompileStateAst
	source := ImportScopedSource(compileState, pkg, file, structName)
	if source == nil {
		return nil
	}
	strct, err := prgrm.StructGet(structName, source.NameGid)
	if err != nil {
		return nil
	}
	return strct
}

// importScopedGlobalPackage returns the package an import into scope brings
// the global name of the current file from, nil when none does.
func importScopedGlobalPackage(compileState *CxCompileState, pkg *ast.CXPackage, globalName stringpool.StringGid) *ast.CXPackage {
	prgrm := compileState.CxCompileStateAst
	source := ImportScopedSource(compileState, pkg, compileState.CxCompileStateFile, globalName)
	if source == nil || !importScopedGlobal(prgrm, source, globalName) {
		return nil
	}
	return source
}

// importScopedMaskCheck reports a local, parameter or result of the function
// being checked that has a name an import into scope brings in, a warning
// under //cx:masking warning.
func importScopedMaskCheck(compileState *CxCompileState, pkg *ast.CXPackage, typeSig *ast.CXTypeSignature, importedName stringpool.StringGid) {
	prgrm := compileState.CxCompileStateAst
	if len(prgrm.ImportScoped) == 0 {
		return
	}
	file, _, _ := ast.CXArgumentDebugPosition(prgrm, typeSig.ArgDetails)
	scoped, position := importScopedFind(compileState, pkg, file, importedName)
	if scoped == nil {
		return
	}
	code := ast.CompileErrorCodeImportMasking
	if compileState.cxCompileStateScopeGlobals.maskingWarning {
		code = ast.CompileErrorCodeImportMaskingWarning
	}
	prgrm.CXProgramCompileErrorAddDebug(code, typeSig.ArgDetails, ast.CompileErrorOperands{int64(importedName), int64(position.ImportFile), int64(position.ImportLine), int64(position.ImportColumn)})
}

// importScopedMaskReport records that the declaration of name at file, line
// and column masks the import into scope at position.
func importScopedMaskReport(prgrm *ast.CXProgram, importedName stringpool.StringGid, file ast.SourceFileGid, line int, column int, position ast.CXProgramImportPosition) {
	prgrm.CXProgramCompileErrorAddPosition(ast.CompileErrorCodeImportMasking, file, line, column, ast.CompileErrorOperands{int64(importedName), int64(position.ImportFile), int64(position.ImportLine), int64(position.ImportColumn)})
}

// ImportScopedCheck reports the names the imports into scope of pkg list that
// the package does not have, and every name they bring in that a global,
// function, type or imported package of pkg, or an earlier import into the
// same scope, has too. It runs once the declarations of pkg are known.
func ImportScopedCheck(compileState *CxCompileState, pkg *ast.CXPackage) {
	prgrm := compileState.CxCompileStateAst
	for index := range prgrm.ImportScoped {
		scoped := &prgrm.ImportScoped[index]
		if scoped.ImportScopedPackage != pkg.NameGid {
			continue
		}
		source, err := prgrm.PackageGet(scoped.ImportScopedSource)
		if err != nil || prgrm.CXProgramImportFailed(source.NameGid) {
			continue
		}
		var names []stringpool.StringGid
		if scoped.ImportScopedNames == nil {
			names = importScopedMembers(compileState, source)
		}
		for _, listed := range scoped.ImportScopedNames {
			if !importScopedMember(compileState, source, listed.ImportScopedNameText) {
				position := listed.ImportScopedNamePosition
				prgrm.CXProgramCompileErrorAddPosition(ast.CompileErrorCodeImportNameUnknown, position.ImportFile, position.ImportLine, position.ImportColumn, ast.CompileErrorOperands{int64(listed.ImportScopedNameText), int64(source.NameGid)})
				continue
			}
			names = append(names, listed.ImportScopedNameText)
		}
		for _, importedName := range names {
			position, _ := importScopedProvides(compileState, scoped, importedName)
			importScopedCheckName(compileState, pkg, index, importedName, position)
		}
	}
}

// importScopedCheckName reports what name, which import number index of pkg
// brings in at position, masks.
func importScopedCheckName(compileState *CxCompileState, pkg *ast.CXPackage, index int, importedName stringpool.StringGid, position ast.CXProgramImportPosition) {
	prgrm := compileState.CxCompileStateAst
	if glbl, err := pkg.GlobalGet(prgrm, importedName); err == nil {
		file, line, column := ast.CXArgumentDebugPosition(prgrm, glbl.ArgDetails)
		importScopedMaskReport(prgrm, importedName, file, line, column, position)
		return
	}
	if fnIdx, found := pkg.Functions[importedName]; found {
		fn := prgrm.CxIrState.CxIrStateCXFunctionFindOrRunEnd(fnIdx)
		importScopedMaskReport(prgrm, importedName, fn.FileName, fn.FileLine, fn.FileColumn, position)
		return
	}
	if strctIdx, found := pkg.Structs[importedName]; found {
		strct := prgrm.StructFromArrayGet(strctIdx)
		importScopedMaskReport(prgrm, importedName, strct.FileName, strct.FileLine, strct.FileColumn, position)
		return
	}
	if _, found := pkg.Imports[importedName]; found {
		imported := prgrm.ImportPositions[ast.CXProgramImportKey{ImportPackage: pkg.NameGid, ImportName: importedName}]
		importScopedMaskReport(prgrm, importedName, imported.ImportFile, imported.ImportLine, imported.ImportColumn, position)
		return
	}
	scoped := &prgrm.ImportScoped[index]
	for earlierIndex := range prgrm.ImportScoped[:index] {
		earlier := &prgrm.ImportScoped[earlierIndex]
		if earlier.ImportScopedPackage != pkg.NameGid || earlier.ImportScopedSource == scoped.ImportScopedSource {
			continue
		}
		if earlier.ImportScopedFileScope && scoped.ImportScopedFileScope && earlier.ImportScopedFile != scoped.ImportScopedFile {
			continue
		}
		if earlierPosition, found := importScopedProvides(compileState, earlier, importedName); found {
			importScopedMaskReport(prgrm, importedName, position.ImportFile, position.ImportLine, position.ImportColumn, earlierPosition)
			return
		}
	}
}

// ImportScopedNamesAdd records a name of import (a, b) "pkg" at its position.
func ImportScopedNamesAdd(compileState *CxCompileState, importedName ast.CXNameText, line int, column int) {
	compileState.cxCompileStateImportScopedNamesPending = append(compileState.cxCompileStateImportScopedNamesPending, ImportScopedName{ImportScopedNameText: importedName, Line: line, Column: column})
}

// ImportScopedNamesTake returns the names ImportScopedNamesAdd recorded and
// forgets them.
func ImportScopedNamesTake(compileState *CxCompileState) []ImportScopedName {
	names := compileState.cxCompileStateImportScopedNamesPending
	compileState.cxCompileStateImportScopedNamesPending = nil
	return names
}
