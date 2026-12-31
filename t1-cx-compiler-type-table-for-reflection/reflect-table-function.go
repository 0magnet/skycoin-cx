package reflecttable

// ReflectTableFunction is a function record. ReflectTableFunctionName is -1 for a function type.
type ReflectTableFunction struct {
	ReflectTableFunctionName    int32
	ReflectTableFunctionInputs  []int32
	ReflectTableFunctionOutputs []int32
}
