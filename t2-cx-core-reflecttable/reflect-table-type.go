package reflecttable

// ReflectTableType is a type record as the compiler builds it.
type ReflectTableType struct {
	ReflectTableTypeKind         int32
	ReflectTableTypeSizeBytes    int32
	ReflectTableTypeAlignment    int32
	ReflectTableTypeName         int32
	ReflectTableTypeElement      int32
	ReflectTableTypeElementCount int32
	ReflectTableTypeFields       []ReflectTableField
	ReflectTableTypeMethods      []ReflectTableMethod
	ReflectTableTypeFunction     int32
}
