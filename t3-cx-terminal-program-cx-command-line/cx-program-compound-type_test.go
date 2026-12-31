package cx

// compoundType is a type made of pointers, slices, arrays and structs, a
// body that sets the result r of a function to a value of it, a statement
// that prints the value v, and the line the statement prints.
type compoundType struct {
	compoundTypeName          string
	compoundTypeValueBody     string
	compoundTypeShowStatement string
	compoundTypeWantLine      string
}
