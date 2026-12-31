package ir

// CxIrImageFileProblem says why CxIrImageFromFileBytesDecodeFof refused a file.
type CxIrImageFileProblem uint32

const (
	// CxIrImageFileProblemNone is a file that decoded.
	CxIrImageFileProblemNone CxIrImageFileProblem = iota
	// CxIrImageFileProblemMagic is a file that does not start with imageFileMagicBytes.
	CxIrImageFileProblemMagic
	// CxIrImageFileProblemVersion is a file another cx version wrote.
	CxIrImageFileProblemVersion
	// CxIrImageFileProblemTruncated is a file that ends inside a field or has
	// bytes after the last one.
	CxIrImageFileProblemTruncated
)
