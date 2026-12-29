package main

// NameReferencePosition is where a declaration starts in its repository.
type NameReferencePosition struct {
	NameReferencePositionRepository NameRepositoryName
	NameReferencePositionFile       NameFilePathText
	NameReferencePositionLine       int
	NameReferencePositionColumn     int
}
