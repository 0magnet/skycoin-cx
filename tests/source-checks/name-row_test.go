package sourcechecks

// NameRow is one declared name and where it is declared.
type NameRow struct {
	NameRowRepository      NameRepositoryName
	NameRowLanguage        NameLanguageName
	NameRowPackage         NamePackageName
	NameRowFile            NameFilePathText
	NameRowLine            int
	NameRowColumn          int
	NameRowDeclaredName    NameDeclaredIdentifier
	NameRowDeclarationType NameDeclarationTypeName
	NameRowParent          NameParentText
	NameRowExported        bool
	NameRowTestFile        bool
}
