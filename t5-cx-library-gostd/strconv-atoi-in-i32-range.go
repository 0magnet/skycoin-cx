package gostd

import (
	"errors"
	"strconv"
)

// strconvAtoiInI32RangeFof is strconv.Atoi of a computer with a 32 bit int: a number
// outside i32 gives the nearest limit of i32 and the range error.
// VIOLATION STRHOT-578: B, strconv.ParseInt takes a string, the copy of the str input, #412.
func strconvAtoiInI32RangeFof(text string) (int, error) {
	parsed, err := strconv.ParseInt(text, 10, 32)
	var numberError *strconv.NumError
	if errors.As(err, &numberError) {
		numberError.Func = "Atoi"
	}
	return int(parsed), err
}
