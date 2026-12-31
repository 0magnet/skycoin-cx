package ast

import ()

// GCFrameRoots are the roots of the frame of a function, built from
// GCFrameRootsCount entries of its ListOfSlots and ListOfPointers.
type GCFrameRoots struct {
	GCFrameRootsRoots []CollectionRoot
	GCFrameRootsCount int
}
