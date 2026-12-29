package gidtag

// GidTagDefinition is one row of GidTagTable. GidTagDefinitionName is also the name of its generated
// constant and its entry in GidTagNameTable. GidTagDefinitionOwner is the package that makes
// Gids of the tag.
type GidTagDefinition struct {
	GidTagDefinitionName    GidTagConstantName
	GidTagDefinitionValue   uint8
	GidTagDefinitionVariant GidVariant
	GidTagDefinitionRange   GidTagRange
	GidTagDefinitionOwner   GidTagOwnerDirectoryName
}
