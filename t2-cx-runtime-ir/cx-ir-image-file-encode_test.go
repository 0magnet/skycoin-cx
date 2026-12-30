package ir

import "testing"

// CxIrImageToFileBytesEncodeFof sizes the file from the image, so no caller passes a file
// too short for it.
func TestUnreachableAssertImageFileEncodeIntoShortFile(t *testing.T) {
	image := CxIrImage{CxIrImageStackSizeBytes: 64, CxIrImageInitialMemoryStart: 64, CxIrImageInitialMemory: make([]byte, 16), CxIrImageEntryInit: CxIrImageFunctionIndexNone}
	file := make([]byte, CxIrImageFileSizeInBytesComputeFof(&image)-1)
	if size := CxIrImageToFileBytesEncodeFon(file, &image); size != -1 {
		t.Errorf("a short file gives %d, want -1", size)
	}
}
