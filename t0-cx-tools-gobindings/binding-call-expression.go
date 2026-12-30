package main

import "strings"

// bindingCallExpression is the Go call of a binding. It is callExpression but
// for two functions whose result depends on the computer. time.Parse compares
// an offset or a zone name with its time zone, so UTC takes its place.
// strconv.Atoi gives an int, which CX holds as an i32, see docs/GoStandardLibrary.md.
func bindingCallExpression(bindings *packageBindings, function functionBinding, arguments []string) string {
	if bindings.BindingsImportPath == "time" && function.FunctionGoCall == "time.Parse" {
		return "time.ParseInLocation(" + strings.Join(arguments, ", ") + ", time.UTC)"
	}
	if bindings.BindingsImportPath == "strconv" && function.FunctionGoCall == "strconv.Atoi" {
		return "strconvAtoiInI32RangeFof(" + strings.Join(arguments, ", ") + ")"
	}
	return callExpression(function, arguments)
}
