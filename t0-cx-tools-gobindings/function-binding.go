package main

// named type bound as a CX function.
type functionBinding struct {
	// FunctionCXName is the name after the package, such as Sqrt or
	// StdEncodingEncodeToString.
	FunctionCXName string
	// FunctionGoCall is the Go expression called, such as math.Sqrt or
	// base64.StdEncoding.EncodeToString. A method of a named type is
	// called on its first input, FunctionGoCall is then the method name.
	FunctionGoCall    string
	FunctionReceiver  bool
	FunctionVariadic  bool
	FunctionInputs    []valueBinding
	FunctionOutputs   []valueBinding
	FunctionGoComment string
}
