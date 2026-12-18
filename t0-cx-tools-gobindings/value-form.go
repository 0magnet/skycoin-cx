package main

// valueForm is how a value crosses between CX and Go.
type valueForm int

const (
	valueFormScalar valueForm = iota
	valueFormString
	valueFormError
	valueFormSlice
)
